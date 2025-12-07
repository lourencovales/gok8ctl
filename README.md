# gok8ctl

A lightweight Kubernetes management CLI tool built in Go, designed for common development and operations workflows.

## Features

**Cluster Management**
- `status` - Comprehensive namespace overview with deployments, services, pods, and events
- `logs` - Stream logs from deployments, services, or individual pods with filtering options
- `exec` - Execute commands in running pods with optional TTY support
- `shell` - Start interactive shell sessions in pods (auto-detects bash/sh/ash)

**Pod Operations**
- `port-forward` - Forward local ports to Kubernetes services
- `debug` - Attach debug containers to running pods using ephemeral containers

**Resource Management**
- `scale` - Scale deployments to desired replica counts
- `restart` - Perform rolling restarts of deployments

**Configuration**
- `config` - Manage CLI configuration (kubeconfig paths, namespaces, aliases)

## Quick Start

```bash
# Show cluster status
gok8ctl status

# Stream logs from all pods in a deployment
gok8ctl logs my-deployment

# Execute commands in a pod
gok8ctl exec my-pod -- ls -la

# Start interactive shell
gok8ctl shell my-pod

# Port forward a service
gok8ctl port-forward my-service 8080:80

# Scale a deployment
gok8ctl scale my-deployment 3

# Debug a pod
gok8ctl debug my-pod
```

## Installation

Download the latest release from the releases page or build from source:

```bash
git clone https://git.assilvestrar.club/lourenco/gok8ctl.git
cd gok8ctl
make build
```

## Requirements

- Go 1.25.4+ (for building)
- kubectl configured with access to your Kubernetes cluster
