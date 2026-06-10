#!/bin/bash
PROJECT_ID=$(gcloud config get-value project)
# Ensure this points to the Artifact Registry path you just successfully pushed to
IMAGE_URL="asia-south1-docker.pkg.dev/$PROJECT_ID/qsp-repo/qsp-pqc-generator"

echo "Deploying to Mumbai (asia-south1)..."
gcloud run deploy qsp-pqc-generator-mumbai \
  --image "$IMAGE_URL" \
  --region asia-south1 \
  --allow-unauthenticated \
  --set-env-vars="TARGET_URL=https://34.70.238.203:636,WEBHOOK_URL=https://qsp-core-982405647677.asia-south1.run.app/api/v1/demo/burst/nodeB,CLOUD_RUN_REGION=asia-south1,ANOMALY_MODE=false"

echo "Deploying to Iowa (us-central1) with Anomaly Mode..."
gcloud run deploy qsp-pqc-generator-iowa \
  --image "$IMAGE_URL" \
  --region us-central1 \
  --allow-unauthenticated \
  --set-env-vars="TARGET_URL=https://34.70.238.203:636,WEBHOOK_URL=https://qsp-core-982405647677.asia-south1.run.app/api/v1/demo/burst/nodeB,CLOUD_RUN_REGION=us-central1,ANOMALY_MODE=true"