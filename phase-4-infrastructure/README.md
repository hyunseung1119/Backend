# Phase 4: Infrastructure

> Terraform + Kubernetes (EKS) + ArgoCD (GitOps)

## 학습 목표

1. Terraform으로 AWS 인프라 프로비저닝 (VPC → EKS → RDS → ElastiCache → MSK)
2. Kubernetes 리소스 관리 (Deployment, Service, Ingress, HPA, PDB)
3. Kustomize로 환경별 설정 관리 (dev/staging/prod)
4. ArgoCD로 GitOps 배포 파이프라인
5. Secrets 관리 (External Secrets Operator + AWS Secrets Manager)

## Terraform 모듈 구조

```
terraform/
├── modules/
│   ├── vpc/              # VPC, Subnet, NAT, IGW, Route Table
│   ├── eks/              # EKS Cluster, Node Group, IRSA
│   ├── rds/              # Aurora PostgreSQL, Subnet Group, SG
│   ├── elasticache/      # Redis Cluster, Subnet Group
│   ├── msk/              # MSK (Kafka) Cluster
│   ├── ecr/              # Container Registry
│   └── monitoring/       # CloudWatch, SNS Alerts
├── environments/
│   ├── dev/
│   │   ├── main.tf
│   │   ├── variables.tf
│   │   └── terraform.tfvars
│   └── prod/
│       ├── main.tf
│       ├── variables.tf
│       └── terraform.tfvars
└── backend.tf            # S3 + DynamoDB remote state
```

## Kubernetes 배포 구조

```
kubernetes/
├── base/                 # Kustomize base
│   ├── user-service/
│   ├── product-service/
│   ├── order-service/
│   ├── payment-service/
│   ├── notification-service/
│   └── api-gateway/
├── overlays/
│   ├── dev/              # 리소스 최소, replicas: 1
│   ├── staging/          # prod 유사, 트래픽 적음
│   └── prod/             # HPA, PDB, 리소스 제한
└── helm-charts/          # 커스텀 Helm charts
```

## 핵심 개념

### Terraform Best Practices
- 모듈화: 재사용 가능한 모듈로 분리
- Remote State: S3 + DynamoDB Lock
- `sensitive = true`: 시크릿 노출 방지
- Plan → Apply 워크플로우 (PR에서 plan 확인)

### EKS 핵심
- IRSA (IAM Roles for Service Accounts): Pod별 최소 권한
- Managed Node Group: 자동 업데이트, 스케일링
- Cluster Autoscaler 또는 Karpenter: 노드 자동 확장
- ALB Ingress Controller: L7 로드밸런싱

### ArgoCD GitOps
- Git = Single Source of Truth
- 자동 동기화: Git 변경 → K8s 자동 배포
- Rollback: Git revert = 인프라 롤백

## 참고 자료
- [Terraform AWS Provider](https://registry.terraform.io/providers/hashicorp/aws/)
- [EKS Best Practices](https://aws.github.io/aws-eks-best-practices/)
- [ArgoCD Getting Started](https://argo-cd.readthedocs.io/)
