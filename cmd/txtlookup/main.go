package main
import("bufio";"fmt";"net";"net/http";"os";"sort")
func main(){c,e:=net.Dial("unix",os.Args[1]);if e!=nil{panic(e)};defer c.Close();s:=bufio.NewScanner(c)
 for s.Scan(){resp,e:=http.DefaultClient.Get("https://dns.google/resolve?name="+s.Text()+"&type=TXT");if e!=nil{continue};var body struct{Answer []struct{Data string `json:"data"`} `json:"Answer"`};_ = json.NewDecoder(resp.Body).Decode(&body);resp.Body.Close()
  vals:=[]string{};for _,a:=range body.Answer{vals=append(vals,a.Data)};sort.Strings(vals);for _,v:=range vals{fmt.Println(v)}
 }
}