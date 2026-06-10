# PQC-TLS Traffic Generator & Anomaly Detection

## Overview
This system validates the performance of **Post-Quantum Cryptography (PQC)** in hybrid environments. It specifically tests **ML-DSA** signature verification on Windows Server 2025 endpoints.

## Testing ML-DSA
The Traffic Generator acts as an active verification client. 
- **Mechanism**: Initiates TLS 1.3 connections to the Windows Server 2025 target.
- **Validation**: Verifies the server's ML-DSA signed certificate chain.
- **Performance**: Captures the latency involved in lattice-based signature verification.

## Architecture
- **Traffic Generator**: Go application running on Google Cloud Run (Mumbai/Iowa).
- **Crypto Stack**: Utilizes standard Go `crypto/tls` with `tls.X25519MLKEM768` for hybrid key exchange and ML-DSA validation.
- **SUT**: Windows Server 2025 (target environment).

## Configuration
- `TARGET_URL`: The Windows Server 2025 endpoint (PQC-enabled).
- `WEBHOOK_URL`: Central telemetry collector.
- `ANOMALY_MODE`: Simulates network jitter to test ML-DSA handshake robustness under load.