// Simple CSV summary utility for the dashboard's exported report
open System
let rows = [| 25.0; 40.0; 55.0 |]
printfn "Average sample: %.2f%%" (Array.average rows)
