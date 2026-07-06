# ASCII Art Web Dockerize

## Description

ASCII Art Web Dockerize is a Go web application that converts user-provided text into ASCII art using different banner styles. This project containerizes the application using Docker, making it portable, easy to deploy, and consistent across different environments.



## Features

* Generate ASCII art from text entered in a web interface.
* Supports three banner styles:

  * Standard
  * Shadow
  * Thinkertoy

* Simple and responsive web interface.
* Containerized with Docker.
* Uses a multi-stage Docker build for a lightweight runtime image.
* Docker image includes metadata labels.



## Technologies Used

* Go
* HTML
* CSS
* Docker



## Project Structure

ascii-art-web-dockerize/
├── banners/
│   ├── shadow.txt
│   ├── standard.txt 
│   └── thinkertoy.txt
├── static/
│   └── style.css
├── template/
│   └── index.html
├── .dockerignore
├── Dockerfile 
├──  go.mod
├── main.go
├── printascii.go
└── README.md



## Prerequisites

Before running this project, ensure you have the following installed:

* Go 1.26.4 or later (for local development)
* Docker



## Clone the Repository

```bash
git clone <repository-url>
cd ascii-art-web-dockerize
```

Replace `<repository-url>` with your Git repository URL.



## Running Without Docker

Run the application locally:

```bash
go run .
```

Open your browser and visit:

```text
http://localhost:8080
```



## Building the Docker Image

Build the Docker image:

```bash
docker build -t ascii-art-web .
```



## Running the Docker Container

Start the container:

```bash
docker run --name ascii-art-container -p 8080:8080 ascii-art-web
```

Open your browser and visit:

```text
http://localhost:8080
```


## Useful Docker Commands

### View Docker Images

```bash
docker images
```

### View Running Containers

```bash
docker ps
```

### View All Containers

```bash
docker ps -a
```

### Stop the Container

```bash
docker stop ascii-art-container
```

### Start the Container

```bash
docker start ascii-art-container
```

### Remove the Container

```bash
docker rm ascii-art-container
```

### Remove Stopped Containers

```bash
docker container prune
```



## Docker Metadata

The Docker image contains the following metadata:

* **Authors:** Goodness Iroegbu, Lovette Duke, Racheal Mfon
* **Version:** 1.0
* **Description:** ASCII Art Web Dockerized Application



## Authors

* Goodness Iroegbu
* Lovette Duke
* Racheal Mfon


## License

This project was developed for educational purposes as part of the Learn2Earn Software Engineering Program.
