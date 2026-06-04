```
podman build -f Dockerfile -t tasks-nginx-1
podman run -d --name tasks-nginx-1-con --replace -p 8080:80 tasks-nginx-1
```
