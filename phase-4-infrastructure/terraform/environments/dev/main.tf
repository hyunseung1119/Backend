# Dev Environment — 학습용 최소 스펙

terraform {
  required_version = ">= 1.9"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }

  # Remote State (S3 + DynamoDB Lock)
  backend "s3" {
    bucket         = "grabticket-terraform-state"
    key            = "dev/terraform.tfstate"
    region         = "ap-northeast-2"
    dynamodb_table = "terraform-lock"
    encrypt        = true
  }
}

provider "aws" {
  region = "ap-northeast-2"

  default_tags {
    tags = {
      Project     = "grabticket"
      Environment = "dev"
      ManagedBy   = "terraform"
    }
  }
}

# ── VPC ──
module "vpc" {
  source       = "../../modules/vpc"
  project_name = "grabticket"
  vpc_cidr     = "10.0.0.0/16"
}

# ── RDS (PostgreSQL) ──
module "rds" {
  source             = "../../modules/rds"
  project_name       = "grabticket"
  vpc_id             = module.vpc.vpc_id
  private_subnet_ids = module.vpc.private_subnet_ids
  instance_class     = "db.t4g.micro"
  allocated_storage  = 20
}

# ── ElastiCache (Redis) ──
module "elasticache" {
  source             = "../../modules/elasticache"
  project_name       = "grabticket"
  vpc_id             = module.vpc.vpc_id
  private_subnet_ids = module.vpc.private_subnet_ids
  node_type          = "cache.t4g.micro"
}

# ── Outputs ──
output "vpc_id" {
  value = module.vpc.vpc_id
}

output "rds_endpoint" {
  value = module.rds.endpoint
}

output "redis_endpoint" {
  value = module.elasticache.endpoint
}
