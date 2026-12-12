# participation-service
Challenge participation logging and supervision microservice for the Mi platform.

## Local development

The cluster itself is first set from the general repository, follow the steps there. 
In order to bring the given microservice up into the cluster, follow the following steps.

```
cd deployment/kind
chmod +x apply.sh

# apply the manifests for this microservice
./apply.sh

# if you now check kubectl get pods, there will be ImagePullBackOff error
# this is caused since you don't have an image locally that could be used for pods
# To fix this, run the next steps
cd ../..
chmod +x build-image.sh

# builds the image, loads it into the kind cluster and triggers the rollout with the new image
./build-image.sh
```

After every change to the codebase just rerun the last command and the rollout in the cluster will be triggered automatically.
```
./build-image.sh
```