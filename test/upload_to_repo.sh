#!/bin/bash

#URL_BASE="http://localhost:8222/artifactory"
URL_BASE="http://localhost:8222/"
REPO_GEN="releases"
REPO_RPM="private"

usage() {
    echo "Deploy a local file to Artifactory keeping the same file name"
    echo "Usage: $0 localFilePath targetRepo targetFolder"
    echo "Example: $0 /tmp/myfile.tgz $REPO_GEN /my/folder"
    echo "Allowed values for targetRepo: $REPO_GEN, $REPO_RPM"
    exit 1
}

normalize_path() {
    local path="$1"
    # Remove duplicate slashes
    echo "$path" | sed 's:/\+:/:g'
}

if [ -z "$2" ]; then
    usage
fi

localFilePath="$1"
targetRepo="$2"
targetFolder="$3"
artifactoryUser="admin"
artifactoryPassword="admin"

if [ ! -f "$localFilePath" ]; then
    echo "ERROR: local file $localFilePath does not exists!"
    exit 1
fi

which md5sum || exit $?
which sha1sum || exit $?
#which sha256sum || exit $?

md5Value="`md5sum "$localFilePath"`"
md5Value="${md5Value:0:32}"
sha1Value="`sha1sum "$localFilePath"`"
sha1Value="${sha1Value:0:40}"
#sha256Value="`sha256sum "$localFilePath"`"
#sha256Value="${sha256Value:0:64}"
fileName="`basename "$localFilePath"`"
destUrl=$(normalize_path "$URL_BASE/$targetRepo/$targetFolder/$fileName")
echo $md5Value $sha1Value $localFilePath

echo "INFO: Uploading $localFilePath to $destUrl"
curl -i -X PUT -u $artifactoryUser:$artifactoryPassword \
 -H "X-Checksum-Md5: $md5Value" \
 -H "X-Checksum-Sha1: $sha1Value" \
 -T "$localFilePath" \
 "$destUrl"

# -H "X-Checksum-Sha256: $sha256Value" \
