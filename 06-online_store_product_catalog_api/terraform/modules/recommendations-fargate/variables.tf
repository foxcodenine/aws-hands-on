variable "name_prefix" {
  type = string
}

variable "vpc_id" {
  type = string
}

variable "private_subnet_ids" {
  type = list(string)
}

variable "table_name" {
  type = string
}

variable "table_arn" {
  type = string
}

variable "alb_security_group_id" {
  type = string
}

variable "image_tag" {
  type    = string
  default = ""
}

variable "alb_arn" {
  type    = string
  default = ""
}
