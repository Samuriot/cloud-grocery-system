#!/usr/bin/env python3
"""
Upload all images from a local directory to S3 bucket.
Usage: python s3.py [images_directory]
"""

import os
import sys
import boto3
from pathlib import Path
from dotenv import load_dotenv

# Load environment variables from .env file
load_dotenv()

# Supported image extensions
IMAGE_EXTENSIONS = {'.jpg', '.jpeg', '.png', '.gif', '.webp', '.svg', '.bmp'}

def get_s3_client():
    """Create and return an S3 client using environment variables."""
    return boto3.client(
        's3',
        aws_access_key_id=os.getenv('AWS_ACCESS_KEY_ID'),
        aws_secret_access_key=os.getenv('AWS_SECRET_ACCESS_KEY'),
        aws_session_token=os.getenv('AWS_SESSION_TOKEN'),  # Required for voclabs
        region_name=os.getenv('AWS_REGION', 'us-east-1')
    )

def get_content_type(filename):
    """Get the content type based on file extension."""
    ext = Path(filename).suffix.lower()
    content_types = {
        '.jpg': 'image/jpeg',
        '.jpeg': 'image/jpeg',
        '.png': 'image/png',
        '.gif': 'image/gif',
        '.webp': 'image/webp',
        '.svg': 'image/svg+xml',
        '.bmp': 'image/bmp',
    }
    return content_types.get(ext, 'application/octet-stream')

def upload_images(images_dir, bucket_name=None):
    """Upload all images from directory to S3 bucket."""
    
    bucket_name = bucket_name or os.getenv('S3_BUCKET_NAME')
    if not bucket_name:
        print("Error: S3_BUCKET_NAME not set in .env file")
        sys.exit(1)
    
    images_path = Path(images_dir)
    if not images_path.exists():
        print(f"Error: Directory '{images_dir}' does not exist")
        sys.exit(1)
    
    s3_client = get_s3_client()
    
    # Find all image files
    image_files = []
    for ext in IMAGE_EXTENSIONS:
        image_files.extend(images_path.glob(f'*{ext}'))
        image_files.extend(images_path.glob(f'*{ext.upper()}'))
    
    if not image_files:
        print(f"No images found in '{images_dir}'")
        return
    
    print(f"Found {len(image_files)} images to upload to '{bucket_name}'")
    print("-" * 50)
    
    uploaded = 0
    failed = 0
    
    for image_path in image_files:
        filename = image_path.name
        content_type = get_content_type(filename)
        
        try:
            with open(image_path, 'rb') as file:
                s3_client.put_object(
                    Bucket=bucket_name,
                    Key=filename,
                    Body=file,
                    ContentType=content_type
                )
            
            url = f"https://{bucket_name}.s3.amazonaws.com/{filename}"
            print(f"✓ Uploaded: {filename}")
            print(f"  URL: {url}")
            uploaded += 1
            
        except Exception as e:
            print(f"✗ Failed: {filename} - {str(e)}")
            failed += 1
    
    print("-" * 50)
    print(f"Done! Uploaded: {uploaded}, Failed: {failed}")

def list_bucket_images(bucket_name=None):
    """List all images in the S3 bucket."""
    
    bucket_name = bucket_name or os.getenv('S3_BUCKET_NAME')
    if not bucket_name:
        print("Error: S3_BUCKET_NAME not set")
        return
    
    s3_client = get_s3_client()
    
    try:
        response = s3_client.list_objects_v2(Bucket=bucket_name)
        
        if 'Contents' not in response:
            print(f"Bucket '{bucket_name}' is empty")
            return
        
        print(f"Images in '{bucket_name}':")
        print("-" * 50)
        
        for obj in response['Contents']:
            key = obj['Key']
            size = obj['Size'] / 1024  # Convert to KB
            url = f"https://{bucket_name}.s3.amazonaws.com/{key}"
            print(f"  {key} ({size:.1f} KB)")
            print(f"    {url}")
            
    except Exception as e:
        print(f"Error listing bucket: {str(e)}")

if __name__ == '__main__':
    upload_images("images")
