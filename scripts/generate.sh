#!/bin/bash
# Proto 代码生成脚本

set -e

echo "Generating proto files..."

# 使用 buf 生成代码
buf generate

echo "Proto generation complete!"

