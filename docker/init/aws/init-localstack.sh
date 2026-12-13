#!/bin/bash
awslocal s3 mb s3://shop-uploads

awslocal sqs create-queue --queue-name shop-events

echo "Created S3 bucket: shop-uploads"