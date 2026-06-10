Fixed commands
See everything the service is logging right now:
bashgcloud logging read \
  "resource.type=cloud_run_revision AND resource.labels.service_name=qsp-pqc-generator-mumbai" \
  --limit 20 \
  --format="table(timestamp,severity,textPayload,jsonPayload.message)"
Filter specifically for telemetry entries:
bashgcloud logging read \
  "resource.type=cloud_run_revision AND resource.labels.service_name=qsp-pqc-generator-mumbai AND (textPayload=~\"(?i)telemetry\" OR jsonPayload.message=~\"(?i)telemetry\")" \
  --limit 20 \
  --format="table(timestamp,severity,jsonPayload.message,textPayload)"
Check Iowa (anomaly mode) alongside Mumbai:
bashgcloud logging read \
  "resource.type=cloud_run_revision AND resource.labels.service_name=qsp-pqc-generator-iowa" \
  --limit 20 \
  --format="table(timestamp,severity,jsonPayload.message,textPayload)"
Check both regions together in one shot:
bashgcloud logging read \
  "resource.type=cloud_run_revision AND (resource.labels.service_name=qsp-pqc-generator-mumbai OR resource.labels.service_name=qsp-pqc-generator-iowa)" \
  --limit 40 \
  --order=desc \
  --format="table(timestamp,resource.labels.service_name,severity,jsonPayload.message)"

Quick diagnostic to run first
Before the telemetry filter, run this to see exactly what your logs actually contain:
bashgcloud logging read \
  "resource.type=cloud_run_revision AND resource.labels.service_name=qsp-pqc-generator-mumbai" \
  --limit 5 \
  --format=json | head -100
That'll show you the raw log structure — specifically whether your generator is writing to textPayload, jsonPayload.message, or something else — so we can pin the exact filter field for telemetry queries going forward.