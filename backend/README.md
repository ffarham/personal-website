# embedding-service


### Docker Instructions

```bash
# build the docker image
docker build --platform linux/arm64,linux/amd64 -t pw.webservice . 

# create a tag for the built image that follows the docker hub repo name
docker tag <IMAGE ID> ffarham/personal:pw.webservice

# push the image to docker hub
docker push ffarham/personal:pw.webservice

# pull the image from docker hub
docker pull ffarham/personal:pw.webservice

# create a container listening to HTTPS requests
docker create --name pw  -p 8103:8103 <IMAGE ID>
```