package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"net/http/httptrace"
	"os"
	"time"
)

type TelemetryPayload struct {
	Timestamp      string  `json:"timestamp"`
	NodeRegion     string  `json:"node_region"`
	TargetHost     string  `json:"target_host"`
	HandshakeMs    float64 `json:"tls_handshake_ms"`
	ExecutionMs    float64 `json:"total_execution_ms"`
	JitterMs       float64 `json:"network_jitter_ms"`
	AnomalyInduced bool    `json:"anomaly_induced"`
	Status         string  `json:"status"`
}

var lastLatency float64

func main() {
	targetURL := os.Getenv("TARGET_URL")
	webhookURL := os.Getenv("WEBHOOK_URL")
	nodeRegion := os.Getenv("CLOUD_RUN_REGION")
	anomalyMode := os.Getenv("ANOMALY_MODE") == "true"

	if targetURL == "" || webhookURL == "" {
		log.Fatal("TARGET_URL and WEBHOOK_URL environment variables are required")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	go telemetryWorker(targetURL, webhookURL, nodeRegion, anomalyMode)

	log.Printf("QSP PQC Generator listening on port %s...", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func telemetryWorker(targetURL, webhookURL, region string, anomalyMode bool) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	// Using finalized ML-KEM constant
	tlsConfig := &tls.Config{
		InsecureSkipVerify: true,
		CurvePreferences: []tls.CurveID{
			tls.X25519MLKEM768,
			tls.X25519,
		},
	}

	transport := &http.Transport{
		TLSClientConfig:       tlsConfig,
		ForceAttemptHTTP2:     true,
		ResponseHeaderTimeout: 5 * time.Second,
	}
	client := &http.Client{Transport: transport}

	for range ticker.C {
		executeHandshake(client, targetURL, webhookURL, region, anomalyMode)
	}
}

func executeHandshake(client *http.Client, target, webhook, region string, anomalyMode bool) {
	var tTLSStart time.Time
	var tTLS time.Duration
	anomalyInduced := false

	if anomalyMode {
		chaos := rand.Float32()
		if chaos < 0.15 {
			time.Sleep(time.Duration(rand.Intn(800)+400) * time.Millisecond)
			anomalyInduced = true
		} else if chaos > 0.90 {
			sendWebhook(client, webhook, TelemetryPayload{
				Timestamp:      time.Now().UTC().Format(time.RFC3339),
				NodeRegion:     region,
				TargetHost:     target,
				Status:         "PACKET_DROPPED",
				AnomalyInduced: true,
			})
			return
		}
	}

	req, _ := http.NewRequest("POST", target, bytes.NewBuffer([]byte(`{"ping":"qsp-auth"}`)))

	trace := &httptrace.ClientTrace{
		TLSHandshakeStart: func() { tTLSStart = time.Now() },
		TLSHandshakeDone: func(cs tls.ConnectionState, err error) {
			if err == nil {
				tTLS = time.Since(tTLSStart)
			}
		},
	}
	req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))

	tStart := time.Now()
	resp, err := client.Do(req)
	totalTime := time.Since(tStart).Seconds() * 1000

	status := "SUCCESS"
	if err != nil {
		status = fmt.Sprintf("FAIL: %v", err)
	} else {
		resp.Body.Close()
	}

	handshakeMs := tTLS.Seconds() * 1000
	jitter := 0.0
	if lastLatency > 0 {
		jitter = handshakeMs - lastLatency
		if jitter < 0 {
			jitter = -jitter
		}
	}
	lastLatency = handshakeMs

	sendWebhook(client, webhook, TelemetryPayload{
		Timestamp:      time.Now().UTC().Format(time.RFC3339),
		NodeRegion:     region,
		TargetHost:     target,
		HandshakeMs:    handshakeMs,
		ExecutionMs:    totalTime,
		JitterMs:       jitter,
		AnomalyInduced: anomalyInduced,
		Status:         status,
	})
}

func sendWebhook(client *http.Client, webhook string, payload TelemetryPayload) {
	data, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", webhook, bytes.NewBuffer(data))
	req.Header.Set("Content-Type", "application/json")
	client.Do(req)
}
