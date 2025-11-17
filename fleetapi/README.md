# Go API Server

Implementation of the Fleet Management Metrics Coding Assessment



### Running the server

To run the server locally:

```
go run main.go
```



### Running the server with Docker

To run the server in a docker container
```
docker build --network=host -t fleetapi .
```

Once the image is built, just run
```
docker run --rm -it -p 6733:6733 fleetapi
```
