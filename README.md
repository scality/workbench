# Workbench

Workbench is a tool for creating a development environment for Scality S3C based on Docker Compose.
It takes a feature based approach allowing users to run only the components needed for their use case.

Workbench requires Docker Compose v2.

## Building

Go 1.24.3 or newer is required to build Workbench.

```shell
> git clone https://github.com/scality/workbench.git
> cd workbench/
> make
```

## Usage

```
Usage: s3c-workbench <command> [flags]

Run a light S3C for development and testing.

Flags:
  -h, --help                 Show context-sensitive help.
      --log-level="info"     Set the log level.
      --log-format="text"    Set the log format. (json, text)
      --templates-dir=""     Directory containing config templates. Overrides embedded templates.

Commands:
  create-env    Create a new S3C workbench environment.
  up            Start a S3C workbench environment.
  configure     Generate configuration files from templates.
  destroy       Destroy a S3C workbench environment.
  down          Stop a S3C workbench environment.
  logs          View logs of a S3C workbench environment.

Run "s3c-workbench <command> --help" for more information on a command.
```

### Environments

The configuration for a workbench is contained in an environment.
Workbench looks for an `env` directory in the current working directory.
Each subdirectory represents an environment of the same name.

A new environment can be created using the `create-env` subcommand

```shell
workbench create-env
```

If no environment name is specified `default` is used.

```shell
> ls env/
default/
> ls env/default/
config/  values.yaml  defaults.env  docker-compose.yaml  logs/
```

### Configuration

Each environment has a `values.yaml` that is used to enable features and configure individual components.

```yaml
global:
  log_level: info

features:
  scuba:
    enabled: false
    enable_service_user: true

  bucket_notifications:
    enabled: false
    targetAuth:
      type: basic
      username: admin
      password: admin123

cloudserver:
  image: ghcr.io/scality/cloudserver:7.70.62

vault:
  image: ghcr.io/scality/vault:7.73.0

backbeat:
  image: ghcr.io/scality/backbeat:9.0.12-federation

s3_metadata:
  image: ghcr.io/scality/metadata:7.70.47-standalone

scuba:
  image: ghcr.io/scality/scuba:1.1.0-preview.5-nodesvc-base

scuba_metadata:
  image: ghcr.io/scality/metadata:7.70.47-standalone

kafka:
  image: bitnami/kafka:3.4.0

zookeeper:
  image: bitnami/zookeeper:3.8.1

redis:
  image: redis:7
```

#### Tenant destinations (BNaaS)

With tenant destinations, each account manages its own notification destinations through the CloudServer destination API.

- Enable it in `values.yaml`. It is off by default. It does nothing unless `bucket_notifications.enabled` is true:

  ```yaml
  features:
    bucket_notifications:
      enabled: true
      tenant_destinations: true
  ```

- The destination records live in their own metadata cluster, `metadata-records`, on bucketd port 29000. Its repd ports start at 24200 and its repd admin ports at 24250, one port for each of its 5 raft members. Its image comes from `records_metadata.image`, or from `s3_metadata.image` when that key is not set.
- Vault gets a second account, so that you can check that one account cannot read the destinations of another:

  | Account | ID | Access key | Secret key |
  | --- | --- | --- | --- |
  | `testaccount` | `123456789012` | `WBTKACCESSI9O3YKIRQ0` | `ICxmNTBbOqijy4rMq/MOP1EPlTMqfsEBLjROcAbN` |
  | `testaccount2` | `123456789013` | `WBTK2ACCESSP4X7NQZ81` | `cXFcmUt3UWx3TWM33Ro3w8329+e/qt2ccrqu/3nT` |

- Name the destination broker `tenant-kafka:9094`. `tenant-kafka` is only a placeholder name. It resolves to no container. The destination API refuses `localhost` and loopback addresses. The API does not resolve names. The delivery side must refuse a name that resolves to a loopback address. Thus, do not map `tenant-kafka` to 127.0.0.1. The backbeat notification populator and processor of the stack deliver to the global destination only, not to tenant destinations.
- An environment created before this version keeps its old `docker-compose.yaml`. That file has no `metadata-records` service, and its `setup-vault` service has no `create-management-account.sh` volume. Delete that file. The next `workbench up` writes the current one.
- A custom compose file needs the `metadata-records` service and the `create-management-account.sh` volume of `setup-vault`. Copy them from the current template. The volume makes `setup-vault` run the script that `configure` rendered last. Without `--overwrite`, `--with-docker-compose` copies the custom file into the environment only when the environment has no `docker-compose.yaml`. `--overwrite` also replaces `values.yaml`. Thus, delete the `docker-compose.yaml` of the environment before the next `workbench up --with-docker-compose <file>`.
- Create a destination:

  ```shell
  cat > body.xml <<'XML'
  <NotificationDestination>
    <Type>kafka</Type>
    <Connection><Brokers><Broker>tenant-kafka:9094</Broker></Brokers><Topic>notifications</Topic></Connection>
    <Auth><Type>none</Type></Auth>
  </NotificationDestination>
  XML
  curl --aws-sigv4 "aws:amz:us-east-1:s3" \
    --user WBTKACCESSI9O3YKIRQ0:ICxmNTBbOqijy4rMq/MOP1EPlTMqfsEBLjROcAbN \
    -X PUT "http://localhost:8000/?notification-destination&name=orders" \
    --data-binary @body.xml
  ```

### Starting a workbench

To start a workbench use `workbench up`.
This will regenerate component files based on the workbench config and run `docker compose up` with the selected feature profiles.

```shell
> workbench up -d
12:38PM INF Configuring environment env/default
12:38PM INF Starting environment command="docker-compose --env-file defaults.env --profile base up --detach"
[+] Running 5/5
 ✔ Container workbench-vault        Healthy                         5.7s
 ✔ Container workbench-s3           Started                         0.2s
 ✔ Container workbench-metadata-s3  Started                         0.2s
 ✔ Container workbench-s3-data      Started                         0.2s
 ✔ Container workbench-setup-vault  Started                         5.8s
```
