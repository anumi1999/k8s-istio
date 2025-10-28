# Cross-Cluster Service Mesh with Istio, Kind and Colima

This project demonstrates a **multi-cluster service mesh** built entirely on **Kind** (Kubernetes-in-Docker) using **Colima** as the Docker runtime.  
It connects two independent Kubernetes clusters via **Istio east-west gateways**, enabling secure mTLS traffic, observability, and cross-cluster service discovery.

## Objective

Design and deploy a **Cross-Cluster Service Mesh** environment that allows microservices running on separate Kubernetes clusters to communicate securely through Istio.

**Key Goals**
- Build two Kubernetes clusters (`cluster-a`, `cluster-b`) using **Kind** on **Colima**.  
- Deploy **Istio** on both clusters.  
- Configure **East-West Gateways** to route traffic between clusters.  
- Enable **mTLS**, **ServiceEntries**, and **VirtualServices** for cross-cluster routing.  
- Demonstrate inter-cluster communication (`app-a → app-b`) over a secure service mesh.  

## Components


| Component | Purpose |
|------------|----------|
| **Kind (Kubernetes-in-Docker)** | Local multi-cluster setup |
| **Colima** | Docker runtime for macOS |
| **Istio (1.22+)** | Service mesh control/data plane |
| **East-West Gateway** | Secure cross-cluster entry/exit |
| **ServiceEntry + DestinationRule** | Cross-cluster routing definitions |
| **Kiali / Prometheus / Grafana** | Mesh visualization and metrics |
| **curlimages/curl** | Lightweight test client |
| **Go / Alpine containers** | Demo microservices (`app-a`, `app-b`) |

## Process

- Step 0: colima start --runtime docker --cpu 4 --memory 8: This would create a docker runtime
- Step 1: Created 2 clusters: cluster-a and cluster-b using Kind
- Step 2: Installed istio on both the clusters
- Step 3: Deploy East-West Gateway
- Step 4: Deploy Demo Apps
- Step 5: Create ServiceEntry in cluster-a that points to cluster-b’s gateway IP
- Step 6: Gateway + VirtualService for app-b in cluster-b.
- Step 7: Apply DestinationRule for mTLS in cluster-a.
- Step 8: Verify
