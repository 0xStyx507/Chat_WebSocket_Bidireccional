output "load_balancer_dns_name" {
  value = aws_lb.main.dns_name
}

output "backend_repository" {
  value = aws_ecr_repository.backend.repository_url
}

output "frontend_repository" {
  value = aws_ecr_repository.frontend.repository_url
}

output "ecs_cluster" {
  value = aws_ecs_cluster.main.name
}

output "rds_endpoint" {
  value     = aws_db_instance.main.address
  sensitive = true
}

output "redis_endpoint" {
  value     = aws_elasticache_replication_group.redis.primary_endpoint_address
  sensitive = true
}
