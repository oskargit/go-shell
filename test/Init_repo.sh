#!/bin/bash

./upload_to_repo.sh testrepo/src/test/test_environment.json releases hosts
./upload_to_repo.sh testrepo/src/test/prod_environment.json releases group_vars
