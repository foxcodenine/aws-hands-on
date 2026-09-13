# __generated__ by Terraform
# Please review these resources and move them into your main configuration files.

# __generated__ by Terraform from "aws-hands-on-725211237961-source"
resource "aws_s3_bucket" "source" {
  bucket              = "aws-hands-on-725211237961-source"
  bucket_namespace    = "global"
  force_destroy       = false
  object_lock_enabled = false
  region              = "eu-west-1"
  tags = {
    Tutorial = "02b_s3_trigger_to_create_thumbnail_images"
  }
  tags_all = {
    Environment = "learning"
    Project     = "aws-hands-on"
    Tutorial    = "02b_s3_trigger_to_create_thumbnail_images"
  }
}

# __generated__ by Terraform from "aws-hands-on-725211237961-source-resized"
resource "aws_s3_bucket" "source-resized" {
  bucket              = "aws-hands-on-725211237961-source-resized"
  bucket_namespace    = "global"
  force_destroy       = false
  object_lock_enabled = false
  region              = "eu-west-1"
  tags = {
    Tutorial = "02b_s3_trigger_to_create_thumbnail_images"
  }
  tags_all = {
    Environment = "learning"
    Project     = "aws-hands-on"
    Tutorial    = "02b_s3_trigger_to_create_thumbnail_images"
  }
}
