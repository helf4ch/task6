```
podman build -f Dockerfile -t tasks-nginx-2 --build-arg greet=hey
podman run -d --name tasks-nginx-2-con --replace -p 8080:80 tasks-nginx-2
```
