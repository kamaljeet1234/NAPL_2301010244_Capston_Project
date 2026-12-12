package main

import (
 "encoding/json"
 "fmt"
 "log"
 "net/http"
 "os"
 "os/exec"
 "sync"
 "time"
)

type Metrics struct {
 Timestamp string `json:"timestamp"`
 Hostname string `json:"hostname"`
 CPU float64 `json:"cpu"`
 RAM float64 `json:"ram"`
 RAMUsed uint64 `json:"ramUsed"`
 RAMTotal uint64 `json:"ramTotal"`
 Disk float64 `json:"disk"`
 DiskUsed uint64 `json:"diskUsed"`
 DiskTotal uint64 `json:"diskTotal"`
 NetIn uint64 `json:"netIn"`
 NetOut uint64 `json:"netOut"`
 Uptime string `json:"uptime"`
}
type psData struct { CPU float64 `json:"cpu"`; RAMUsed uint64 `json:"ramUsed"`; RAMTotal uint64 `json:"ramTotal"`; DiskUsed uint64 `json:"diskUsed"`; DiskTotal uint64 `json:"diskTotal"`; NetIn uint64 `json:"netIn"`; NetOut uint64 `json:"netOut"`; Boot string `json:"boot"` }
var mu sync.Mutex
var prevIn,prevOut uint64
var prevTime time.Time
var netInRate,netOutRate uint64

func readWindowsMetrics() (Metrics,error) {
 script := `$ErrorActionPreference='Stop'; $cpu=(Get-CimInstance Win32_PerfFormattedData_PerfOS_Processor | Where-Object Name -eq '_Total').PercentProcessorTime; $os=Get-CimInstance Win32_OperatingSystem; $total=[double]$os.TotalVisibleMemorySize*1024; $free=[double]$os.FreePhysicalMemory*1024; $disk=Get-CimInstance Win32_LogicalDisk -Filter "DeviceID='C:'"; $nets=Get-CimInstance Win32_PerfFormattedData_Tcpip_NetworkInterface; $boot=$os.LastBootUpTime.ToString('o'); $ni=($nets | Measure-Object BytesReceivedPerSec -Sum).Sum; $no=($nets | Measure-Object BytesSentPerSec -Sum).Sum; [pscustomobject]@{cpu=[double]$cpu;ramUsed=[uint64]($total-$free);ramTotal=[uint64]$total;diskUsed=[uint64]($disk.Size-$disk.FreeSpace);diskTotal=[uint64]$disk.Size;netIn=[uint64]$ni;netOut=[uint64]$no;boot=$boot} | ConvertTo-Json -Compress`
 cmd:=exec.Command("powershell","-NoProfile","-NonInteractive","-ExecutionPolicy","Bypass","-Command",script)
 output,err:=cmd.Output(); if err!=nil{return Metrics{},fmt.Errorf("Windows metric query failed: %w",err)}
 var d psData; if err=json.Unmarshal(output,&d);err!=nil{return Metrics{},fmt.Errorf("metric data parsing failed: %w",err)}
 host,_:=os.Hostname()
 diskPct:=0.0; if d.DiskTotal>0 { diskPct=float64(d.DiskUsed)/float64(d.DiskTotal)*100 }
 uptime:="Unknown"; if t,e:=time.Parse(time.RFC3339,d.Boot);e==nil { uptime=time.Since(t).Round(time.Second).String() }
 // Network values are the current aggregate interface throughput in bytes/second.
 mu.Lock(); netInRate=d.NetIn; netOutRate=d.NetOut; mu.Unlock()
 return Metrics{Timestamp:time.Now().Format(time.RFC3339),Hostname:host,CPU:d.CPU,RAM:float64(d.RAMUsed)/float64(d.RAMTotal)*100,RAMUsed:d.RAMUsed,RAMTotal:d.RAMTotal,Disk:diskPct,DiskUsed:d.DiskUsed,DiskTotal:d.DiskTotal,NetIn:netInRate,NetOut:netOutRate,Uptime:uptime},nil
}
func main(){
 http.Handle("/",http.FileServer(http.Dir("web")))
 http.HandleFunc("/api/health",func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","application/json");fmt.Fprint(w,`{"status":"ok","metrics":"windows host metrics"}`)})
 http.HandleFunc("/api/metrics",func(w http.ResponseWriter,r *http.Request){m,err:=readWindowsMetrics();w.Header().Set("Content-Type","application/json");if err!=nil{http.Error(w,err.Error(),500);return};json.NewEncoder(w).Encode(m)})
 log.Println("Real Windows host metrics dashboard: http://localhost:8080")
 log.Fatal(http.ListenAndServe(":8080",nil))
}
