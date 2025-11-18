# Fleet API

## Running the server

To run the server from source code, execute on the same folder of this README.md:

```shell
go run main.go
```



To build and run the docker container, execute:

```shell
docker build --network=host -t fleetapi .
docker run --rm -it -p 6733:6733 fleetapi
```

The server will be available at `http://localhost:6733`, using the simulator default port.



## Running the tests

To run the tests, execute:

```shell
go test -timeout 30s -coverprofile=coverage.out fleetapi/fleetapi
```

Coverage as of this commit is 95.1% of statements.



## Architecture Overview

The code is organized in the `fleetapi` package, which contains handlers for processing device stats and heartbeats.

Here's a bid eye view of the code:

- handlers for processing GET and POST requests 
- models for representing the content of requests and responses
- store logic for managing device data
- configuration loads devices' CSV file
- decoding functions for parsing JSON requests
- server setup for routing HTTP requests with the GIN framework


`PERSONAL NOTE:` One update I would suggest to this project to make the code easier to look at and maintain is to create folders under fleetapi with the above areas in mind.

Example:
- fleetapi/handlers/
- fleetapi/handlers/models/
- fleetapi/handlers/decoding/
- fleetapi/config/
- fleetapi/store/


`PERSONAL NOTE:` For a project the size of this one, prefixing the files with handler_, model_, store_ was probably enough.
But as the project grows, it will be easier to find things if they are organized in folders.

That in Go will require managing new packages on top of the fleetapi one.



## Docker

The Dockerfile is set up to build and run the server inside a container.

`PERSONAL NOTE:` In production, it's undesirable to include the CSV file inside the container image.
A better approach would be to mount it as a volume when running the container.



## openapi

Openapi helped define the API contract and generate initial code scaffolding for the handlers and models.



