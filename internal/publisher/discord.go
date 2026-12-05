package publisher

import (
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "strconv"
 "strings"
 "time"

 "github.com/mistowest/misters-news/internal/model"
)
type Publisher struct{webhook string;client *http.Client;interval time.Duration;lastSent time.Time}
func New(webhook string,timeout,interval time.Duration)*Publisher{return &Publisher{webhook:webhook,client:&http.Client{Timeout:timeout},interval:interval}}
type embed struct{Title string `json:"title"`;URL string `json:"url"`;Description string `json:"description,omitempty"`;Color int `json:"color"`;Footer footer `json:"footer"`;Fields []embedField `json:"fields,omitempty"`;Timestamp string `json:"timestamp,omitempty"`}
type embedField struct{Name string `json:"name"`;Value string `json:"value"`;Inline bool `json:"inline"`}
type footer struct{Text string `json:"text"`}
type payload struct{Embeds []embed `json:"embeds"`}
var categoryNames=map[string]string{"general":"Tecnologia geral","cybersecurity":"Cibersegurança","ai":"Inteligência artificial","development":"Desenvolvimento","infrastructure":"Infraestrutura","linux":"Linux e open source","hardware":"Hardware","science":"Ciência e engenharia","geotechnology":"Geotecnologia","mobile":"Dispositivos móveis","startups":"Startups e negócios","telecom":"Telecomunicações","privacy":"Privacidade e direitos digitais","data":"Dados e bancos de dados","gaming":"Games e desenvolvimento de jogos","space":"Espaço e exploração espacial","robotics":"Robótica e automação"}
func(p *Publisher)Publish(ctx context.Context,n model.News)error{
 if !p.lastSent.IsZero()&&p.interval>0{wait:=time.Until(p.lastSent.Add(p.interval));if wait>0{timer:=time.NewTimer(wait);defer timer.Stop();select{case<-ctx.Done():return ctx.Err();case<-timer.C:}}}
 color:=0x5865F2;switch n.Priority{case"critical":color=0xED4245;case"high":color=0xFEE75C}
 desc:=n.Description;if len([]rune(desc))>3000{desc=string([]rune(desc)[:2997])+"..."}
 title:=n.Title;if len([]rune(title))>250{title=string([]rune(title)[:247])+"..."}
 category:=categoryNames[n.Category];if category==""{category=n.Category}
 fields:=[]embedField{{Name:"Categoria",Value:category,Inline:true},{Name:"Prioridade",Value:strings.ToUpper(n.Priority),Inline:true},{Name:"Relevância",Value:fmt.Sprintf("%d/100",n.Score),Inline:true}}
 if len(n.Tags)>0{fields=append(fields,embedField{Name:"Também relacionado",Value:strings.Join(n.Tags,", ")})}
 e:=embed{Title:title,URL:n.URL,Description:desc,Color:color,Footer:footer{Text:fmt.Sprintf("%s • %s • %s",n.Source,n.Language,n.SourceType)},Fields:fields}
 if !n.PublishedAt.IsZero(){e.Timestamp=n.PublishedAt.UTC().Format(time.RFC3339)}
 body,err:=json.Marshal(payload{Embeds:[]embed{e}});if err!=nil{return err}
 for attempt:=0;attempt<8;attempt++{
  req,err:=http.NewRequestWithContext(ctx,http.MethodPost,p.webhook,bytes.NewReader(body));if err!=nil{return err};req.Header.Set("Content-Type","application/json")
  resp,err:=p.client.Do(req);if err!=nil{return err};responseBody,_:=io.ReadAll(io.LimitReader(resp.Body,1<<20));resp.Body.Close()
  if resp.StatusCode>=200&&resp.StatusCode<300{p.lastSent=time.Now();return nil}
  if resp.StatusCode!=http.StatusTooManyRequests{return fmt.Errorf("Discord webhook HTTP %d: %s",resp.StatusCode,strings.TrimSpace(string(responseBody)))}
  delay:=retryDelay(resp.Header.Get("Retry-After"),responseBody);if delay<time.Second{delay=time.Second};timer:=time.NewTimer(delay);select{case<-ctx.Done():timer.Stop();return ctx.Err();case<-timer.C:}
 }
 return fmt.Errorf("Discord continuou retornando HTTP 429 após 8 tentativas")
}
func retryDelay(header string,body []byte)time.Duration{
 if v,err:=strconv.ParseFloat(strings.TrimSpace(header),64);err==nil&&v>=0{return time.Duration(v*float64(time.Second))}
 var data struct{RetryAfter float64 `json:"retry_after"`};if json.Unmarshal(body,&data)==nil&&data.RetryAfter>0{return time.Duration(data.RetryAfter*float64(time.Second))};return 5*time.Second
}
