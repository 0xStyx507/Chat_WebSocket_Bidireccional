variable "aws_region" {
  type    = string
  default = "us-east-1"
}

variable "project_name" {
  type    = string
  default = "relay-chat"
}

variable "environment" {
  type    = string
  default = "production"
}

variable "vpc_cidr" {
  type    = string
  default = "10.20.0.0/16"
}

variable "domain_name" {
  type        = string
  description = "Public DNS name used by the frontend and API."
}

variable "certificate_arn" {
  type        = string
  description = "Optional ACM certificate ARN. When set, HTTP redirects to HTTPS."
  default     = ""
}

variable "backend_image" {
  type        = string
  description = "Optional backend image. Defaults to the managed ECR repository."
  default     = null
  nullable    = true
}

variable "frontend_image" {
  type        = string
  description = "Optional frontend image. Defaults to the managed ECR repository."
  default     = null
  nullable    = true
}

variable "image_tag" {
  type    = string
  default = "latest"
}

variable "db_password" {
  type      = string
  sensitive = true
}

variable "redis_auth_token" {
  type      = string
  sensitive = true
  default   = null
  nullable  = true
}

variable "jwt_secret" {
  type      = string
  sensitive = true
}

variable "backend_count" {
  type    = number
  default = 2
}

variable "frontend_count" {
  type    = number
  default = 2
}
