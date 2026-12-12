# Cloud-Based VM Resource Monitor (Windows desktop mode)

## Language implementation
- Go: HTTP dashboard backend and real Windows host metrics through Windows CIM queries.
- F#: sample report summary module.
- Clojure: sample threshold evaluation module.
- Kotlin: sample remote-agent health check.

The dashboard's backend metrics endpoint queries Windows performance/operating-system information through PowerShell/CIM, invoked by Go. PowerShell is a Windows system query mechanism, not an additional project implementation language.

## Run
1. Install Go.
2. Open this folder in VS Code.
3. Double-click `start.bat`, or run `go run .` in the project folder.
4. Open http://localhost:8080

Metrics currently read on Windows:
- CPU utilization from Win32_PerfFormattedData_PerfOS_Processor (_Total)
- RAM used/total from Win32_OperatingSystem
- C: drive used/total from Win32_LogicalDisk
- Network aggregate interface throughput from Win32_PerfFormattedData_Tcpip_NetworkInterface
- Host uptime based on OS boot time

Network shows aggregate throughput in KB/s, and storage currently uses C: only.
Metric readings depend on Windows CIM availability and may fluctuate. The project is not a Prometheus/Grafana installation and this build targets the local Windows host. For remote hosts, install a separately configured agent and secure access; don't expose agent ports publicly without authentication/firewall controls.
