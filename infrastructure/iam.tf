#############################################
# IAM role + policy for backend EC2 (S3 access)
#############################################

resource "aws_iam_role" "backend_role" {
  name = "${var.app_name}-backend-role"

  assume_role_policy = jsonencode({
    Version : "2012-10-17",
    Statement : [
      {
        Effect : "Allow",
        Principal : {
          Service : "ec2.amazonaws.com"
        },
        Action : "sts:AssumeRole"
      }
    ]
  })

  tags = {
    Name = "${var.app_name}-backend-role"
  }
}

resource "aws_iam_policy" "backend_s3_policy" {
  name        = "${var.app_name}-backend-s3"
  description = "Allow backend to access S3 bucket for images"

  policy = jsonencode({
    Version : "2012-10-17",
    Statement : [
      {
        Effect : "Allow",
        Action : [
          "s3:GetObject",
          "s3:PutObject",
          "s3:DeleteObject"
        ],
        Resource : "${aws_s3_bucket.images.arn}/*"
      },
      {
        Effect : "Allow",
        Action : [
          "s3:ListBucket"
        ],
        Resource : "${aws_s3_bucket.images.arn}"
      }
    ]
  })
}

resource "aws_iam_role_policy_attachment" "backend_attach_s3" {
  role       = aws_iam_role.backend_role.name
  policy_arn = aws_iam_policy.backend_s3_policy.arn
}

resource "aws_iam_instance_profile" "backend_profile" {
  name = "${var.app_name}-backend-profile"
  role = aws_iam_role.backend_role.name
}
