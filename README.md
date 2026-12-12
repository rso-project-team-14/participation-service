# participation-service
Challenge participation logging and supervision microservice for the Mi platform.

## Local development

The cluster itself is first set from the general repository, follow the steps there. 
In order to bring the given microservice up into the cluster, run the following command.

```bash
chmod +x bootstrap.sh
./bootstrap.sh
```

When changing the application code, the imge can be rebuilt and updated in the cloud.

```bash
# builds the image, loads it into the kind cluster and triggers the rollout with the new image
./build-image.sh
```

On the other hand, after changing the deployment files in `deployment/kind`, you should run:

```bash
cd deployment/kind
./apply.sh
```
