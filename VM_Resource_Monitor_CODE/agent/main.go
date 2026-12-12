package main
import("encoding/json";"net/http";"os";"runtime";"time")
type Data struct{Timestamp string `json:"timestamp"`; Host string `json:"hostname"`; CPU float64 `json:"cpu"`; RAM float64 `json:"ram"`; Disk float64 `json:"disk"`; Uptime string `json:"uptime"`}
var boot=time.Now()
func main(){host,_:=os.Hostname();http.HandleFunc("/metrics",func(w http.ResponseWriter,r *http.Request){var m runtime.MemStats;runtime.ReadMemStats(&m);json.NewEncoder(w).Encode(Data{time.Now().Format(time.RFC3339),host,float64(runtime.NumGoroutine()*4)%100,float64(m.Sys%100000000)/1000000,float64(time.Now().Unix()%100),time.Since(boot).Round(time.Second).String()})});http.ListenAndServe(":9091",nil)}
