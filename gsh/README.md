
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
    cd test
    docker compose up --build --detach
## Test SSH connection (pwd supersecret)
    ssh johndoe@localhost -p 2222
## Test via doo
    doo sshconf johndoe@localhost -p 2222
    
## Stop test container
    docker compose down

## Build and run via docker
    docker build -t my-go-doo-host:latest -f ./Dockerfile .
    docker run -it --rm --name my-go-doo-host-container --hostname doohost --port 2222:22  my-go-doo-host:latest

# TODO
## 2026 Jul
* Error printing command. Executing gsh command: gsh import from from myhost file /tmp/my_file.txt

## 2026 Jun
* Command export group get error and freezes.
    Error: unexpected status: 404 Not Found

## 2026 - Mars
* Add export sshkey on both group level and host - Done
* Add sshpass support. Menu edit sshpass
* Favorite flag, Add a checkbox in group configuration if the hosts should be visible on the main goto page.
* Default dir for files import/export shall be configurable on both group or host level.

## 2026 - May
* Dynamic host group which list active docker and podman containers.
* Executable for docker or podman in config file.
* Flag host group as favorites.
* Default host group.
