(ns vmmonitor.alerts)
(defn evaluate [cpu ram cpu-limit ram-limit]
  (cond
    (> cpu cpu-limit) {:level "warning" :message "CPU threshold exceeded"}
    (> ram ram-limit) {:level "warning" :message "RAM threshold exceeded"}
    :else {:level "ok" :message "No thresholds exceeded"}))
(println (evaluate 70 60 80 85))
