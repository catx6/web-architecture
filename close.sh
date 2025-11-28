#bin/bash
echo "close"
docker kill $(docker ps -q) 2>/dev/null
docker ps
