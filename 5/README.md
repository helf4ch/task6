```
podman build -f Dockerfile -t tasks-nginx-5
podman run -d --name tasks-nginx-5-con --replace -p 8080:80 -v ./html:/usr/share/nginx/html:Z tasks-nginx-5
```
