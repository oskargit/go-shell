# Use the official Alpine Linux image
FROM alpine:latest

# Install any required packages (optional)
RUN apk --no-cache add \
    curl \
    httpie \
    jq \
    kafkacat \
    iputils-ping \
    netcat-openbsd \
    net-tools \
    postgresql-client \
    openssh \
    openssh-client \
    bash

# Generate SSH host keys
RUN ssh-keygen -A

# Configure SSH
RUN mkdir -p /run/sshd && \
    echo "root:password" | chpasswd && \
    sed -i 's/#PermitRootLogin prohibit-password/PermitRootLogin yes/' /etc/ssh/sshd_config

# Common bashrc
COPY src/scripts/bashrc /etc/bashrc
RUN echo 'if [ -f /etc/bashrc ]; then . /etc/bashrc; fi' >> /etc/profile

# Fix the root guy
#RUN usermod --shell /bin/bash root

# Add user 'johndoe'
RUN adduser --disabled-password --gecos "" johndoe && \
echo "johndoe:supersecret" | chpasswd #&& \
#usermod --shell /bin/bash johndoe \
RUN mkdir /home/johndoe/scripts/
COPY testhost/src/scripts/*.sh  /home/johndoe/scripts/
RUN chown -R johndoe /home/johndoe/scripts
RUN chmod 770 /home/johndoe/scripts/*

#sed -i 's|johndoe:[^:]*:[^:]*:[^:]*:[^:]*:[^:]*:/bin/ash|johndoe:x:x:x:x:x:/bin/bash|' /etc/passwd
#cat /etc/passwd
#sed -i 's|/home/johndoe:/bin/sh|/home/johndoe:/bin/bash|' /etc/passwd
#adduser --shell /bin/bash --disabled-password --gecos "" johndoe
#adduser --shell /bin/bash --disabled-password --gecos "" janedoe

EXPOSE 22

# Set the working directory
#WORKDIR /app

# Copy test files or scripts (optional)
#COPY . .
#COPY ./src/scripts/bashrc /root/.bashrc
# Default command
#CMD ["/usr/bin/sh"]
# Start SSH daemon
CMD ["/usr/sbin/sshd", "-D"]