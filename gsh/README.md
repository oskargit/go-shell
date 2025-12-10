
# Ref 
https://github.com/rivo/tview/tree/master/demos

# Build
    go build -o doo
# Command 
doo
    goto /go
    install / in
    copy /cp
    configure /conf
    setup ssh


# Test
## Build and start test container
    cd docker
    docker compose up --build --detach
## Test SSH connection
    ssh johndoe@localhost -p 2222
## Test via doo
    doo sshconf johndoe@localhost -p 2222
    
## Stop test container
    docker compose down

## Build and run via docker
    docker build -t my-go-doo-host:latest -f ./Dockerfile .
    docker run -it --rm --name my-go-doo-host-container --hostname doohost --port 2222:22  my-go-doo-host:latest
