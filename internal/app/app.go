package app

import (
 "context"
 "encoding/json"
 "fmt"
 "log"
 "os"
 "time"

 "github.com/mistowest/misters-news/internal/classifier"
 "github.com/mistowest/misters-news/internal/collector"
 "github.com/mistowest/misters-news/internal/config"
 "github.com/mistowest/misters-news/internal/model"
 "github.com/mistowest/misters-news/internal/publisher"
 "github.com/mistowest/misters-news/internal/storage"
)

type App struct{cfg config.Config;collector *collector.Collector;store *storage.Store;publishers map[string]*publisher.Publisher;sources []model.Source}
func New(cfg config.Config)(*App,error){
 data,err:=os.ReadFile(cfg.SourcesPath);if err!=nil{return nil,fmt.Errorf("ler fontes: %w",err)}
 var configured []model.Source;if err:=json.Unmarshal(data,&configured);err!=nil{return nil,fmt.Errorf("fontes inválidas: %w",err)}
 sources:=[]model.Source{};seen:=map[string]bool{}
 for _,source:=range configured{
  if source.Name==""||source.URL==""{return nil,fmt.Errorf("fonte com nome ou URL vazio")}
  if seen[source.URL]{log.Printf("fonte duplicada ignorada: %s",source.URL);continue};seen[source.URL]=true
  if !source.Enabled{continue};if source.Category==""{source.Category="general"};if source.Type==""{source.Type="editorial"};if source.MaxItems<=0{source.MaxItems=10};sources=append(sources,source)
 }
 if len(sources)==0{return nil,fmt.Errorf("nenhuma fonte habilitada")}
 store,err:=storage.Open(cfg.DatabasePath);if err!=nil{return nil,err}
 publishers:=map[string]*publisher.Publisher{}
 for language,webhook:=range cfg.Webhooks{if webhook==""{store.Close();return nil,fmt.Errorf("webhook não configurado para %s",language)};publishers[language]=publisher.New(webhook,cfg.HTTPTimeout,cfg.PublishInterval)}
 for _,language:=range []string{"pt-BR","en","es","other"}{if publishers[language]==nil{store.Close();return nil,fmt.Errorf("publisher não configurado para %s",language)}}
 return &App{cfg:cfg,collector:collector.New(cfg.HTTPTimeout),store:store,publishers:publishers,sources:sources},nil
}
func(a *App)Close()error{return a.store.Close()}
func(a *App)Run(ctx context.Context)error{
 log.Printf("MisTers News iniciado: intervalo_coleta=%s fontes_ativas=%d destinos=4",a.cfg.PollInterval,len(a.sources))
 if err:=a.cycle(ctx);err!=nil{log.Printf("ciclo inicial: %v",err)}
 ticker:=time.NewTicker(a.cfg.PollInterval);defer ticker.Stop()
 for{select{case<-ctx.Done():return ctx.Err();case<-ticker.C:if err:=a.cycle(ctx);err!=nil{log.Printf("ciclo: %v",err)}}}
}
func(a *App)cycle(ctx context.Context)error{
 for _,source:=range a.sources{
  items,err:=a.collector.Fetch(ctx,source);if err!=nil{log.Printf("coleta %s: %v",source.Name,err);continue}
  if len(items)>source.MaxItems{items=items[:source.MaxItems]}
  added:=0
  for _,n:=range items{
   n.Language=classifier.Detect(n.Title+" "+n.Description);n.SourceType=source.Type
   analysis:=classifier.Analyze(n.Title+" "+n.Description,source.Category)
   n.Category,n.Tags,n.Priority,n.Score=analysis.Category,analysis.Tags,analysis.Priority,analysis.Score
   ok,err:=a.store.Insert(n);if err!=nil{log.Printf("persistência %s: %v",source.Name,err);continue};if ok{added++}
  }
  if added>0{log.Printf("%s: %d notícia(s) nova(s)",source.Name,added)}
 }
 pending,err:=a.store.Pending(100);if err!=nil{return err}
 for _,n:=range pending{
  destination:=n.Language;if destination!="pt-BR"&&destination!="en"&&destination!="es"{destination="other"}
  target:=a.publishers[destination];if target==nil{return fmt.Errorf("destino Discord não configurado para %s",destination)}
  if err:=target.Publish(ctx,n);err!=nil{return fmt.Errorf("publicar notícia %d no canal %s: %w",n.ID,destination,err)}
  if err:=a.store.MarkPublished(n.ID);err!=nil{return fmt.Errorf("marcar notícia %d: %w",n.ID,err)}
  log.Printf("publicada canal=%s categoria=%s prioridade=%s score=%d fonte=%s título=%s",destination,n.Category,n.Priority,n.Score,n.Source,n.Title)
 }
 return nil
}
