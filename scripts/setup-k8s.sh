#!/usr/bin/env bash
set -euo pipefail
minikube start --driver=docker --cpus=4 --memory=8192
minikube addons enable metrics-server
minikube addons enable ingress
minikube image load go-streaming-analytics:local
kubectl create namespace streaming --dry-run=client -o yaml | kubectl apply -f -
helm repo add bitnami https://charts.bitnami.com/bitnami --force-update
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts --force-update
helm repo add grafana https://grafana.github.io/helm-charts --force-update
helm repo update
helm upgrade --install redis bitnami/redis -n streaming -f k8s/redis-values.yaml --wait --timeout 5m
kubectl apply -f k8s/app.yaml
kubectl rollout status deployment/stream -n streaming --timeout=180s
helm upgrade --install prometheus prometheus-community/prometheus -n monitoring --create-namespace -f monitoring/prometheus-values.yaml --wait --timeout 5m
helm upgrade --install grafana grafana/grafana -n monitoring -f monitoring/grafana-values.yaml --wait --timeout 5m
