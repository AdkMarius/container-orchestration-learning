# Basis of a container and docker engine

- Basis example to run a container with Go language (file `./main.go`)
- Manual procedure to run a container : (file `./manual-procedure.md`)

## What's a container ?

A lightweight, standalone, and executable software package that contains everything an application needs to run reliably across different computing environments.

### What's Docker ?

> Docker is an open platform for developing, shipping, and running applications. Docker enables you to separate your applications from your infrastructure so you can deliver software quickly. With Docker, you can manage your infrastructure in the same ways you manage your applications. By taking advantage of Docker's methodologies for shipping, testing, and deploying code, you can significantly reduce the delay between writing code and running it in production.

## Docker's Architecture

Docker uses a client-server architecture. The Docker client talks to the Docker daemon, which does the heavy lifting of building, running, and distributing your Docker containers. The Docker client and daemon can run on the same system, or you can connect a Docker client to a remote Docker daemon. The Docker client and daemon communicate using a REST API, over UNIX sockets or a network interface. Another Docker client is Docker Compose, that lets you work with applications consisting of a set of containers.

```mermaid
flowchart LR
    subgraph client["Client"]
        build[docker build]
        run[docker run]
        pull[docker pull]
    end
    subgraph host["Docker Host"]
        daemon[Docker Daemon]
        subgraph imagesH["Images"]
            img_redis[redis]
            img_node[node]
            img_debian[debian]
            img_etc[...]
        end
        subgraph containers["Containers"]
            ct_node[node container]
            ct_redis[redis container]
            ct_mysql[mysql container]
            ct_etc[...]
        end
    end
    subgraph registry["Registry"]
        subgraph imagesR["Images"]
            reg_nginx[nginx]
            reg_postgres[PostgreSQL]
            reg_etc[...]
        end
        subgraph extensions["Extensions"]
            ext_jfrog[JFrog]
            ext_etc[...]
        end
        subgraph plugins["Plugins"]
            plg_docker[docker]
            plg_etc[...]
        end
    end
    build --> daemon
    run --> daemon
    pull --> daemon
    daemon --> imagesH
    imagesH --> containers
    imagesR --> imagesH
    daemon --> registry
```

### The Docker daemon

The Docker daemon `dockerd` listens for `Docker API` requests and manages `Docker objects` such as **images, containers, networks, and volumes**. A daemon can also communicate with other daemons to manage Docker services.

### The Docker client

The Docker client `docker` is the primary way that many Docker users interact with Docker. When you use commands such as `docker run`, the client sends these commands to **dockerd**, which carries them out. The docker command uses the Docker API. The Docker client can communicate with more than one daemon.

### Docker Desktop

Docker Desktop is an easy-to-install application for Mac, Windows, or Linux environment that enables to build and share containerized applications and microservices. **Docker Desktop includes the Docker daemon (dockerd), the Docker client (docker), Docker Compose, Docker Content Trust, Kubernetes, and Credential Helper**.

### Docker registries

**A Docker registry stores Docker images**. Docker Hub is a public registry that anyone can use, and Docker looks for images on Docker Hub by default. Possible to run own private registry.

### Docker objects

Docker objects implie images, containers, networks, volumes, plugins, and others.

## Docker Deamon : Container runtimes

`Docker Engine or Daemon` uses `containerd called container manager or high-level runtime` for managing the container lifecycle, which includes creating, starting, and stopping containers. By default, `containerd` uses `runc as its container/low-level/OCI runtime`.

You can use any runtime that implements the `containerd shim API`. Such runtimes ship with a _containerd shim_, and you can use them without any additional configuration. See Use containerd shims.

Examples of runtimes that implement their own containerd shims include:

- Wasmtime
- gVisor
- Kata Containers

> [Container runtimes link](https://docs.docker.com/engine/daemon/alternative-runtimes/)

The containerd image store is the default storage backend for Docker Engine 29.0 and later on fresh installations. If you upgraded from an earlier version, your daemon continues using the legacy graph drivers (overlay2) until you enable the containerd image store.

### Why use the containerd image store

The `containerd image store` uses `snapshotters` to manage how image layers are stored and accessed on the filesystem. This differs from the classic graph drivers like *overlay2*.

The containerd image store enables:

- Building and storing multi-platform images locally. With classic storage drivers, you need external builders for multi-platform images.
- Working with images that include attestations (provenance, SBOM). These use image indices that the classic store doesn't support.
- Running Wasm containers. The containerd image store supports WebAssembly workloads.
- Using advanced snapshotters. containerd supports pluggable snapshotters that provide features like lazy-pulling of images (stargz) or peer-to-peer image distribution (nydus, dragonfly).

### Disk space usage

The **containerd image store** uses more disk space than the legacy storage drivers for the same images. This is because containerd stores images in both compressed and uncompressed formats, while the legacy drivers stored only the uncompressed layers.

When you pull an image, containerd keeps the compressed layers (as received from the registry) and also extracts them to disk. This dual storage means each layer occupies more space. The compressed format enables faster pulls and pushes, but requires additional disk capacity.

> [!TIP]
> **Important:** containerd uses a separate storage path from the Docker data directory. If you previously configured a custom data directory for Docker (for example, to use a different partition), containerd's storage is not automatically moved to that location. You need to configure containerd's data directory separately to avoid filling your root partition.
>
> To configure containerd's data directory, see [Configure the data directory location](https://docs.docker.com/engine/daemon/#configure-the-data-directory-location).

If disk space is constrained, consider the following:

- Regularly prune unused images with docker image prune
- Use docker system df to monitor disk usage
- Configure the data directory to use a partition with adequate space

### Lazy pulling

**With lazy pulling, containers can start before their images are fully downloaded.** Remote snapshotters fetch layer data from the registry as containers need it.

Docker Engine enables lazy pulling by default when configured to use the `nydus`, `overlaybd`, `soci`, or `stargz` snapshotter. _With other snapshotters, including the default `overlayfs`, Docker downloads all layer content before the container starts unless you explicitly enable lazy pulling._

During a lazy pull, Docker skips downloading a layer if the snapshotter can mount it remotely or already has its snapshot. Docker downloads all other layers. For example, the `stargz` snapshotter can mount `eStargz` layers remotely, but plain gzip layers must be downloaded unless their snapshots already exist.

> [See the full page here on containerd image store](https://docs.docker.com/engine/storage/containerd/)

## Open Container Initiative

The **Open Container Initiative** is an open governance structure for the express purpose of creating open industry standards around container formats and runtimes.

Established in June 2015 by Docker and other leaders in the container industry, the **OCI** currently contains three specifications: the `Runtime Specification (runtime-spec), the Image Specification (image-spec) and the Distribution Specification (distribution-spec).` The Runtime Specification outlines how to run a “filesystem bundle” that is unpacked on disk. At a high-level an OCI implementation would download an OCI Image then unpack that image into an OCI Runtime filesystem bundle. At this point the OCI Runtime Bundle would be run by an OCI Runtime.

This entire workflow should support the UX that users have come to expect from container engines like Docker and rkt: primarily, the ability to run an image with no additional arguments:

- docker run example.com/org/app:v1.0.0
- rkt run example.com/org/app,version=v1.0.0

To support this UX the OCI Image Format contains sufficient information to launch the application on the target platform (e.g. command, arguments, environment variables, etc). This specification defines how to create an OCI Image, which will generally be done by a build system, and output an [image manifest](https://github.com/opencontainers/image-spec/blob/main/manifest.md), a [filesystem (layer) serialization](https://github.com/opencontainers/image-spec/blob/main/layer.md), and an [image configuration](https://github.com/opencontainers/image-spec/blob/main/config.md). At a high level the image manifest contains metadata about the contents and dependencies of the image including the content-addressable identity of one or more filesystem serialization archives that will be unpacked to make up the final runnable filesystem. The image configuration includes information such as application arguments, environments, etc. The combination of the image manifest, image configuration, and one or more filesystem serializations is called the OCI Image.

Docker is donating its container format and runtime, runC, to the OCI to serve as the cornerstone of this new effort. It is available now at https://github.com/opencontainers/runc.

> [More on Open Containers Initiative website](https://opencontainers.org/)

### Recap

| Component | Common name | What it does |
|---|---|---|
| `docker` | CLI / client | Sends your commands to dockerd over its REST API (`/var/run/docker.sock`) |
| `dockerd` | Docker daemon / Docker Engine | The Docker API, plus builds (BuildKit), networks, volumes, Compose/Swarm features. It handles none of the container execution itself. |
| `containerd` | **High-level runtime** | Pulls and stores images, prepares the filesystem (snapshots), manages the **lifecycle**: create, start, stop, pause, delete. Its own API is gRPC. |
| `containerd-shim-runc-v2` | Shim | One per container. It is the container's parent process, keeps stdio and the exit code, and lets the container survive a restart of containerd or dockerd |
| `runc` | **Low-level runtime** (OCI runtime) | Reads an OCI *bundle* (`config.json` + rootfs), creates the namespaces and cgroups, runs the process, **then exits** |

## Docker basics

### Why Docker?

- Every app needs a set of services and libraries, which can be **incompatible** with each other (versions, dependencies) and differ between dev / test / staging / prod.
- Docker runs each app **with its dependencies** in an isolated environment: a **container**.
- Docker is **not a hypervisor**: it creates no OS per container and reuses the host's Linux kernel → light (MB), starts in under a second.
- **Docker Hub** (hub.docker.com) is the public registry of ready-made images (`mongo`, `mysql`, `redis`, `wordpress`…).
- **Image** = read-only template; **container** = a running instance of an image with its own writable layer. You build your own images with a **Dockerfile**, which replaces a written deployment guide.

### Container lifecycle

- `docker run` = pull the image if missing + create + start. Each `run` creates a **new** container.
- A stopped container is not deleted (`docker ps -a`) until `docker rm`.
- A container lives **as long as its main process**: `docker run ubuntu` exits immediately because bash has no terminal and nothing to do. A container is meant to run one task/service, not to stay up like a VM.

### Attached / detached / interactive

- By default `run` is **attached** (output in your terminal); `-d` runs it **detached** in the background.
- Containers write to stdout but don't read stdin unless you pass `-i` (keep stdin open) and `-t` (allocate a terminal) → `-it`.

### `docker run` vs `docker exec`

| | `docker run IMAGE CMD` | `docker exec CONTAINER CMD` |
|---|---|---|
| Creates | A **new** container from an image | Nothing: runs an **extra process** in an existing container |
| Container must be running | No | **Yes** (`is not running` error otherwise) |
| When the command ends | The container stops (it was its main process) | Only that process ends, the container keeps running |
| Typical use | Start a service or a one-off task | Debug, inspect, run an admin command (`mysql`, `mongosh`…) |

- **Which shell?** `bash` exists in Debian/Ubuntu-based images; Alpine and BusyBox images only have **`sh`** (`docker exec -it web sh`). `exec: "bash": executable file not found` means there is no bash: use `sh`.
- **`-it` only for interactive sessions.** A one-shot command doesn't need it: `docker exec web ls /usr/share/nginx/html`.
- **Redirections run on *your* side**: `docker exec web echo hi > /tmp/f` writes `/tmp/f` on the **host**. To redirect inside the container, wrap it in a shell: `docker exec web sh -c 'echo hi > /tmp/f'`.
- **Changes made with `exec` live in the container's writable layer**: they survive `stop`/`start`, but are **lost on `docker rm`**, and a new container from the same image won't have them. To keep files, use a volume or bind mount; to ship them, put them in the image (Dockerfile).

### Ports

- Reaching a container by its IP is impractical: the IP changes and is only reachable from the host.
- `-p host_port:container_port` publishes the service on the host. You can run several instances on different host ports.

### Storage and volumes

- Every change made inside a container lives in its writable layer and **disappears with the container**. The next container starts clean from the image.
- To persist data (e.g. `/var/lib/mysql`), mount a directory from outside: `-v host_path:container_path` (bind mount) or `-v volume_name:container_path` (named volume, managed by Docker).

### Environment variables

- Configure a container without rebuilding the image: `-e KEY=value`. The app reads it with `System.getenv("KEY")` (Java) or `getenv('KEY')` (PHP).
- **Official images are configured this way**, and each image documents its own variables on its Docker Hub page (section *Environment Variables*): e.g. `MONGO_INITDB_ROOT_USERNAME` for `mongo`, `MYSQL_ROOT_PASSWORD` for `mysql`, `ME_CONFIG_MONGODB_SERVER` for `mongo-express`. Read that page first instead of guessing.
- `--env-file .env` loads many variables from a file (one `KEY=value` per line), which keeps passwords out of your shell history.

> [!WARNING]
> **`*_INITDB_*` / `*_ROOT_PASSWORD` variables only work on the first start, with an empty data directory.** Database images (mongo, mysql, postgres…) use them to create the user when they initialise `/data/db` or `/var/lib/mysql`. If the volume already contains a database (e.g. a volume name reused from another project), they are **silently ignored**: the user doesn't exist and clients fail with `Authentication failed`. Use a new volume, or delete the old one (data lost), to re-initialise.

### Restart policies and startup order

`--restart` tells the daemon what to do when the container's main process exits, or when the daemon/host restarts:

| Policy | Restarts the container… |
|---|---|
| `no` (default) | Never |
| `on-failure[:N]` | Only if it exits with a non-zero code (at most N times) |
| `always` | Always, and at daemon start, even if you stopped it by hand before a reboot |
| `unless-stopped` | Always, except if you stopped it yourself |

```bash
docker run -d --restart unless-stopped --name db mongo
docker update --restart no db          # change it on an existing container
```

**Startup order:** a client container (web app, admin UI) often starts faster than its database. If it can't connect at startup, it may exit or keep failing. Options:

- Start the database first and wait until it's ready (`docker logs -f db`), then start the client; or simply `docker start` the client again.
- Give the client a restart policy (`on-failure`, `unless-stopped`) so it retries.
- In Compose, `depends_on` alone only waits for the container to be **started**, not **ready**. Add a `healthcheck` to the database and `condition: service_healthy`:

```yaml
services:
  db:
    image: mongo:7
    healthcheck:
      test: ["CMD", "mongosh", "--quiet", "--eval", "db.adminCommand('ping').ok"]
      interval: 10s
      retries: 5
  admin:
    image: mongo-express
    depends_on:
      db:
        condition: service_healthy     # wait until the healthcheck passes
    restart: unless-stopped
```

### Networks

| Mode | Option | Behaviour |
|---|---|---|
| bridge (default) | *(none)* | Private network (172.17.0.0/16); reach the outside via NAT, publish ports with `-p` |
| host | `--network host` | Shares the host's network stack: no isolation, no `-p` needed |
| none | `--network none` | Loopback only, no network |

- Containers on the same network can talk by IP, or **by container name** thanks to Docker's embedded DNS.
- Name resolution only works on a **user-defined network** (`docker network create`). On the default `bridge`, containers only see each other by IP.

### Outdated vs current

Things you still find in old tutorials, and what to use today:

| Outdated / wrong | Use instead |
|---|---|
| `--link c1:alias` to connect containers (legacy, default bridge only) | Put both on the same network: `docker network create appnet` then `--network appnet`, and use the container name as hostname |
| Embedded DNS "at `172.0.0.11`" | It's **`127.0.0.11`**, inside each container on a user-defined network |
| `docker-compose` (v1, Python) | `docker compose` (v2, CLI plugin) |
| `docker scan` | `docker scout cves <image>` |
| Package `docker-engine` (old name) | `docker-ce` from Docker's official repository |
| `mysql:5.7` and other end-of-life tags | A supported tag, e.g. `mysql:8.4`; always pin a version instead of `latest` |
| `mongo` shell (`docker exec -it db mongo`) | `mongosh` (the legacy `mongo` shell was removed from the images in MongoDB 6.0) |
| `db.coll.insert(...)` in MongoDB | `insertOne(...)` / `insertMany(...)` (`insert` is deprecated) |
| `-v` for everything | Still works, but `--mount type=bind\|volume,src=...,dst=...` is more explicit and fails if the host path is missing instead of silently creating it |

## Commands

> A container shares the kernel of the machine running `dockerd`.

### Which machine / kernel am I on?

```bash
hostname                                         # show or set the system's host name
uname -r                                         # host kernel
docker run --rm alpine uname -r                  # same kernel as the host running dockerd
docker info --format '{{.Name}} {{.KernelVersion}}'
docker context ls                                # is docker pointing at a remote daemon?
```

### Container → host process

```bash
docker run -d --name test --memory 256m --cpus 0.5 nginx
PID=$(docker inspect -f '{{.State.Pid}}' test)   # host PID of the container's PID 1
grep NSpid /proc/$PID/status                     # PID on the host and inside the container
tr '\0' ' ' < /proc/$PID/cmdline                 # command being run
sudo ls /proc/$PID/root/                         # the container's filesystem, seen from the host
```

### Namespaces

```bash
sudo ls -l /proc/$PID/ns                         # container namespaces (inode numbers)
ls -l /proc/self/ns                              # my shell's namespaces: different inodes = isolated
```

### cgroup (v2)

```bash
cat /proc/$PID/cgroup                            # 0::/system.slice/docker-<id>.scope
CG=/sys/fs/cgroup$(cut -d: -f3 /proc/$PID/cgroup)
cat $CG/memory.max                               # --memory limit (bytes)
cat $CG/memory.current                           # current memory usage
cat $CG/cpu.max                                  # "50000 100000" = --cpus 0.5
cat $CG/pids.max                                 # --pids-limit
cat $CG/cgroup.procs                             # every PID in the container
systemd-cgls                                     # cgroup tree
systemd-cgtop                                    # live usage per cgroup
```

#### Reading `cpu.max`

`cpu.max` holds **two numbers in microseconds**: `QUOTA PERIOD`.

```
200000 100000
  │       └─ period: 100 000 µs = 100 ms
  └───────── quota:  200 000 µs = 200 ms
```

Meaning: **in every 100 ms slice, the container's processes may use 200 ms of CPU time in total.** Using 200 ms of CPU in 100 ms of real time is only possible by running on **several cores at once**, so this is the equivalent of **2 CPUs at 100 %**.

**Number of CPUs = quota ÷ period.**

| Docker option | `cpu.max` | Meaning |
|---|---|---|
| *(no limit)* | `max 100000` | No quota: the container can use everything |
| `--cpus 0.5` | `50000 100000` | Half a CPU |
| `--cpus 1` | `100000 100000` | 1 CPU |
| `--cpus 2` | `200000 100000` | 2 CPUs |

What it does **not** mean:

- **The container is not pinned to 2 specific cores.** It can run on every core of the host, but its **total** usage is capped at 2 CPUs. Pinning to specific cores is `--cpuset-cpus 0,1`, which sets another file: `cpuset.cpus`.
- **It's not a reservation.** On a busy host the container can get less. The quota is a **maximum**.

**Throttling:** when the processes have used their 200 ms before the 100 ms slice ends, the kernel **pauses** them until the next slice. `cpu.stat` shows it:

```bash
cat $CG/cpu.stat
# nr_periods 1520        ← 100 ms slices elapsed
# nr_throttled 37        ← slices in which the container was paused
# throttled_usec 912345  ← total time spent paused (µs)
```

If `nr_throttled` keeps climbing, the app is being slowed down by the limit: a classic cause of slowness in a container.

```bash
# Try it: 4 busy loops, but capped at 2 CPUs
docker run -d --name burn --cpus 2 alpine sh -c 'for i in 1 2 3 4; do yes > /dev/null & done; wait'
docker stats --no-stream burn      # CPU % ≈ 200 % (100 % = 1 core), not 400 %
CG=/sys/fs/cgroup$(cut -d: -f3 /proc/$(docker inspect -f '{{.State.Pid}}' burn)/cgroup)
cat $CG/cpu.max                    # 200000 100000
cat $CG/cpu.stat                   # nr_throttled increases
docker rm -f burn
```

### Runtime chain (dockerd → containerd → shim → runc)

```bash
docker run -d alpine sleep 300
ps -ef --forest | grep -B2 "sleep 300"           # containerd-shim is the container's parent (runc has exited)
ps -ef | grep -E 'dockerd|containerd' | grep -v grep
sudo ctr -n moby containers ls                   # query containerd directly ("moby" = Docker's namespace)
docker info --format '{{.DefaultRuntime}}'       # runc
```

### Everyday commands

```bash
# Images
docker pull nginx                                # download an image
docker images                                    # local images (= docker image ls)
docker rmi <image>                               # delete an image

# Lifecycle
docker run nginx                                 # attached: Ctrl+C stops it
docker run -d --name web nginx                   # detached, with a name
docker ps                                        # running containers
docker ps -a                                     # all containers, stopped included
docker ps -a --filter ancestor=nginx             # containers created from an image
docker ps -a --filter status=exited              # stopped containers (crashed ones too)
docker stop web                                  # stop (container still exists)
docker start web                                 # restart the same container
docker rm web                                    # delete (docker rm -f = stop + delete)
docker run --rm alpine echo hi                   # delete automatically on exit

# Interact
docker run -it ubuntu bash                       # interactive shell (exit = container stops)
docker exec -it web bash                         # shell in an already running container
docker attach web                                # reattach to the main process's stdout
docker logs -f web                               # container output
docker inspect web                               # full JSON config (IP, mounts, env...)
docker exec web ls /usr/share/nginx/html         # one-shot command, no -it needed
docker exec -it web sh                           # shell in Alpine/BusyBox images (no bash)
docker exec web sh -c 'echo hi > /tmp/f'         # redirection inside the container
docker cp ./index.html web:/usr/share/nginx/html/    # copy host → container
docker cp web:/etc/nginx/nginx.conf .            # copy container → host
docker restart web                               # stop + start
docker top web                                   # processes running in the container
docker stats --no-stream                         # CPU / memory / network per container

# Ports
docker run -d -p 8089:80 nginx                   # http://192.168.56.11:8089 from the laptop

# Volumes
docker run --rm -v /srv/docker_data:/data alpine ls /data           # bind mount
docker volume create mysql_data
docker run -d -v mysql_data:/var/lib/mysql -e MYSQL_ROOT_PASSWORD=root mysql:8.4   # named volume

# Environment variables
docker run -e USER_MYSQL=root myWebApp

# Networks
docker run --network none alpine ip a            # loopback only
docker run --network host nginx                  # host network stack
docker network ls
docker network create appnet                     # user-defined bridge → DNS by name
```

### Example: MySQL + Apache on a shared network

```bash
docker network create appnet

docker run -d --name mysql_c1 --network appnet \
  -v /srv/docker_data/mysql:/var/lib/mysql \
  -e MYSQL_ROOT_PASSWORD=mypassword mysql:8.4

docker exec -it mysql_c1 mysql -uroot -p         # then: CREATE DATABASE test_db; SHOW DATABASES;

docker stop mysql_c1 && docker rm mysql_c1       # data stays in /srv/docker_data/mysql
# re-run the same docker run → test_db is still there

docker run -d --name apache_c2 --network appnet -p 80:80 \
  -v /srv/docker_data/php:/var/www/html php:8.3-apache
# PHP code reaches the DB with host "mysql_c1" (replaces the deprecated --link)
```

### Cleanup

```bash
docker rm -f test
docker rm -v test                                # also delete its *anonymous* volumes (named ones are kept)
docker container prune                           # remove all stopped containers
docker image prune                               # remove dangling images (-a: every unused image)
docker volume prune                              # remove unused volumes (anonymous only by default; -a: named too)
docker system df                                 # disk usage
docker system prune                              # stopped containers + unused networks + dangling images + build cache
```

> [!CAUTION]
> - `docker system prune -a` deletes **every image not used by a container**, so everything is downloaded again next time. Adding `--volumes` also deletes unused **anonymous** volumes.
> - `docker volume prune -a` deletes unused **named** volumes too, e.g. a database volume whose container you just removed to recreate it. Run `docker volume ls` first: there is no undo.

## Storage

Docker storage covers two different concepts:

- Container data persistence: How to store application data outside containers using volumes, bind mounts, and tmpfs mounts. This data persists independently of container lifecycle.
- Daemon storage backends (containerd image store and storage drivers): How the daemon stores image layers and container writable layers on disk.

### Container layer basics

By default all files created inside a container are stored on a writable container layer that sits on top of the read-only, immutable image layers.

Data written to the container layer doesn't persist when the container is destroyed. This means that it can be difficult to get the data out of the container if another process needs it.

The writable layer is unique per container. You can't easily extract the data from the writeable layer to the host, or to another container.

### Storage mount options

Docker supports the following types of storage mounts for storing data outside of the writable layer of the container:

- Volume mounts
- Bind mounts
- tmpfs mounts
- Image mounts
- Named pipes

#### Volume mounts

Volumes are persistent storage mechanisms managed by the Docker daemon. They retain data even after the containers using them are removed. Volume data is stored on the filesystem on the host, but in order to interact with the data in the volume, you must mount the volume to a container. Directly accessing or interacting with the volume data is unsupported, undefined behavior, and may result in the volume or its data breaking in unexpected ways.

Volumes are ideal for performance-critical data processing and long-term storage needs. Since the storage location is managed on the daemon host, volumes provide the same raw file performance as accessing the host filesystem directly.

Volume can be created explicitly using the `docker volume create` command, or Docker can create a volume during container or service creation.

Volumes are a good choice for the following use cases:

- Volumes are easier to back up or migrate than bind mounts.
- You can manage volumes using Docker CLI commands or the Docker API.
- Volumes work on both Linux and Windows containers.
- Volumes can be more safely shared among multiple containers.
- New volumes can have their content pre-populated by a container or build.
- When your application requires high-performance I/O.

Volumes use `rprivate (recursive private) bind propagation`, and bind propagation isn't configurable for volumes.

- **Named vs anonymous**: a named volume (`mydata:/data`) is reused by name. An anonymous one (`-v /data`) gets a random ID, is never reused automatically, and is deleted with the container only if it was started with `--rm`.
- **Lifecycle**: removing a container never removes its named volumes. Clean them up with `docker volume rm` or `docker volume prune`.
- **Missing volume**: if it doesn't exist, Docker creates it empty, with `-v` or `--mount`.
- **Pre-population**: an **empty** volume mounted on a directory that already has files (e.g. `/usr/share/nginx/html`) gets those files copied into it, unless you set `volume-nocopy`. A **non-empty** volume hides what the image had at that path.
- **`-v` vs `--mount`**: same result, but `--mount` is explicit (`key=value`, any order) and is **required** for driver options (`volume-opt`), mounting a subdirectory (`volume-subpath`) and Swarm services.
- **Databases: mount the right path.** The data directory is given in the image's Docker Hub page: `/var/lib/mysql` (MySQL/MariaDB), `/var/lib/postgresql/data` (PostgreSQL ≤ 17), `/data/db` (MongoDB). Mount a named volume there, then `docker rm` + `docker run` with the same `-v` finds the data again.
- **Images with a `VOLUME` instruction** (mysql, postgres, mongo…) get an **anonymous volume** if you don't mount anything there. The data is then not in the container layer, but in a volume with a random name that a new container won't reuse: it looks lost, and these volumes pile up (`docker volume ls`, `docker rm -v`, `docker volume prune`).
- **Read-only**: `:ro` with `-v`, `readonly` with `--mount`. The same volume can be read-write in one container and read-only in another.
- **Drivers**: `local` by default. The `local` driver can also mount NFS/CIFS, and plugins add other backends (SFTP, S3…) without changing the app.

```bash
# Manage
docker volume create mydata
docker volume ls
docker volume inspect mydata                     # "Mountpoint": /var/lib/docker/volumes/mydata/_data
docker volume rm mydata
docker volume prune                              # remove all unused volumes

# Mount (both lines are equivalent)
docker run -d --name web -v nginx-vol:/usr/share/nginx/html nginx
docker run -d --name web --mount type=volume,src=nginx-vol,dst=/usr/share/nginx/html nginx

# Read-only
docker run -d -v nginx-vol:/usr/share/nginx/html:ro nginx
docker run -d --mount src=nginx-vol,dst=/usr/share/nginx/html,readonly nginx

# Subdirectory of a volume (must already exist)
docker run --rm --mount src=logs,dst=/logs alpine mkdir -p /logs/app1
docker run -d --mount src=logs,dst=/var/log/app1,volume-subpath=app1 app1

# Anonymous volume removed on exit, named one kept
docker run --rm -v /foo -v awesome:/bar busybox top

# Backup a volume to a tar in the current directory, then restore it
docker run --rm --volumes-from dbstore -v $(pwd):/backup ubuntu tar cvf /backup/backup.tar /dbdata
docker run --rm --volumes-from dbstore2 -v $(pwd):/backup ubuntu bash -c "cd /dbdata && tar xvf /backup/backup.tar --strip 1"
```

In Compose, declare the volume at the top level. `docker compose up` creates it once and reuses it afterwards. Use `external: true` for a volume created outside Compose.

```yaml
services:
  frontend:
    image: node:lts
    volumes:
      - myapp:/home/node/app
volumes:
  myapp:
    # external: true
```

> [Full page: Volumes](https://docs.docker.com/engine/storage/volumes/)

#### Bind mounts

Bind mounts create a direct link between a host system path and a container, allowing access to files or directories stored anywhere on the host. Since they aren't isolated by Docker, both non-Docker processes on the host and container processes can modify the mounted files simultaneously.

Use bind mounts when you need to be able to access files from both the container and the host.

Bind mounts are appropriate for the following types of use case:

- Sharing source code or build artifacts between a development environment on the Docker host and a container.

- When you want to create or generate files in a container and persist the files onto the host's filesystem.

- Sharing configuration files from the host machine to containers. This is how Docker provides DNS resolution to containers by default, by mounting /etc/resolv.conf from the host machine into each container.

Bind mounts are also available for builds: you can bind mount source code from the host into the build container to test, lint, or compile a project.

- **Bind mount vs volume**: a bind mount uses **any path you choose** on the host; a volume lives in Docker's own area (`/var/lib/docker/volumes`) and is managed by Docker. Use a bind mount when you edit files on the host (source code, config); use a volume for app data (databases).
- **Missing host path**, the main difference between the two syntaxes:
  - `-v` silently **creates it as an empty directory** (owned by root). A typo in the path gives you an empty mount instead of an error.
  - `--mount` **fails** with `bind source path does not exist`, unless you add `bind-create-src`.
- **Hides the container's content**: mounting over a non-empty directory hides what the image had there, and nothing is copied (unlike an empty volume). Mounting over the wrong path (e.g. `/usr`) can break the container.
- **Live editing**: a change on the host is visible in the container immediately, without restart (e.g. edit an HTML file served by nginx and reload the page). That's the usual dev workflow.
- **Prefer mounting a directory over a single file.** Many editors (vim, VS Code…) save by writing a new file and renaming it: a bind-mounted *file* keeps pointing to the old one, so the container doesn't see your edits until it restarts. A mounted *directory* doesn't have this problem.
- **Read-write on the host by default**: the container can modify or delete host files, as root. Add `ro` / `readonly` unless the container really needs to write.
- **Read-only is recursive** on kernel ≥ 5.12; control sub-mounts with `bind-recursive=enabled|disabled|writable|readonly` (`--mount` only).
- **Paths are on the daemon's host**, not the client: with a remote daemon, or from your laptop to the VM, the path must exist on the machine running `dockerd`.
- **Less portable**: the container depends on the host's directory layout.
- **Propagation**: decides whether *new mounts* inside the bind path are seen on the other side (see below). The default is fine for almost everything.

> [!WARNING]
> **SELinux (Rocky / RHEL / Fedora, so the lab VM):** with SELinux enforcing, the container gets `Permission denied` on bind-mounted files. Add a label with `-v` (`--mount` can't do it):
> - `:z` = content shared between several containers
> - `:Z` = content private to this container
>
> This **relabels the files on the host**. Never use it on system directories (`/home`, `/usr`, `/etc`…), as it can make the host unusable.

###### Bind propagation

Propagation is about **mounts, not files**. Files in a bind mount are always shared: it's the same directory on disk. But each container has its own **mount namespace** (its own list of mount points), so if something is **mounted** inside the bind path *after* the container started (a USB disk, an NFS share, a tmpfs), propagation decides whether the other side sees it.

| Mode | New mount on the **host** → visible in the container? | New mount in the **container** → visible on the host? |
|---|---|---|
| `private` (default) | No | No |
| `slave` | Yes | No |
| `shared` | Yes | Yes |

The `r` prefix (`rprivate`, `rslave`, `rshared`) makes it **recursive**: the rule also applies to mounts that already exist deeper in the directory. The default is `rprivate`. It can only be changed for bind mounts, on Linux.

**Example:** `/mnt/data` is bind-mounted on `/data`, then a disk is mounted on the host at `/mnt/data/usb`. With `rprivate`, the container sees an empty `/data/usb`. With `rslave`, it sees the disk's content.

**When you need it:** almost only for containers whose job is about mounts. Monitoring agents (node-exporter, cAdvisor) use `rslave` to see disks the host mounts later. Storage plugins (Kubernetes CSI, NFS/FUSE helpers) use `rshared` so the host can use what they mount. `rshared` lets a container change the host's mounts, which is why it isn't the default.

```bash
# Try it: a mount made on the host after start is visible with rslave, not with the default
mkdir -p /tmp/src
docker run -d --name prop -v /tmp/src:/data:rslave alpine sleep 1d
sudo mkdir /tmp/src/sub && sudo mount -t tmpfs tmpfs /tmp/src/sub && sudo touch /tmp/src/sub/hello
docker exec prop ls /data/sub                    # rslave → hello | without :rslave → empty
sudo umount /tmp/src/sub && docker rm -f prop
```

```bash
# Mount the current directory (both lines are equivalent)
docker run -d --name dev -v "$(pwd)":/app nginx
docker run -d --name dev --mount type=bind,src="$(pwd)",dst=/app nginx

# Read-only
docker run -d -v "$(pwd)"/config:/etc/myapp:ro myapp
docker run -d --mount type=bind,src="$(pwd)"/config,dst=/etc/myapp,readonly myapp

# --mount fails if the path is missing, unless you allow creating it
docker run --rm --mount type=bind,src=/srv/mydir,dst=/mnt,bind-create-src alpine ls /mnt

# SELinux label (needed on the Rocky VM)
docker run -d -v "$(pwd)"/site:/usr/share/nginx/html:ro,z -p 8080:80 nginx

# Check how it is mounted ("Type": "bind", "RW": false for read-only)
docker inspect -f '{{json .Mounts}}' dev
```

In Compose, relative paths are resolved from the `compose.yaml` directory (both syntaxes are explained in [Mounts in Compose](#mounts-in-compose-short-vs-long-syntax)):

```yaml
services:
  frontend:
    image: node:lts
    volumes:
      - ./static:/opt/app/static:ro        # short syntax
      - type: bind                         # long syntax
        source: ./config
        target: /opt/app/config
        read_only: true
```

> [Full page: Bind mounts](https://docs.docker.com/engine/storage/bind-mounts/)

#### Mounts in Compose: short vs long syntax

Every mount of a service goes in its `volumes:` list, whatever its type (volume, bind, tmpfs). It can be written in two ways, the Compose equivalents of `-v` and `--mount`.

##### Short syntax: `[SOURCE:]TARGET[:MODE]`

```yaml
volumes:
  - db_data:/var/lib/mysql            # SOURCE is a name       → named volume
  - ./src:/app                        # SOURCE starts with . / → bind mount
  - /etc/localtime:/etc/localtime:ro  # MODE: ro, rw (default), z, Z (SELinux)
  - /tmp/cache                        # no SOURCE              → anonymous volume
```

- The **first character of SOURCE** decides the type: `.` or `/` (or `~`) = bind mount, otherwise = named volume.
- A missing host path is **created silently** as an empty directory, like `-v`.
- Use it for everyday mounts: it's short, readable, and covers most cases.

##### Long syntax: one key per option

```yaml
volumes:
  - type: bind                        # volume | bind | tmpfs | image | npipe
    source: ./config
    target: /etc/myapp
    read_only: true
    bind:
      create_host_path: false         # fail if ./config is missing (like --mount)
      selinux: z
      propagation: rslave
  - type: volume
    source: logs
    target: /var/log/app
    volume:
      subpath: app1                   # mount only a subdirectory of the volume
      nocopy: true                    # don't copy the image's files into an empty volume
  - type: tmpfs
    target: /tmp
    tmpfs:
      size: 64m                       # tmpfs size limit: long syntax only
```

Use it when you need an option the short syntax can't express (`subpath`, `nocopy`, `propagation`, `create_host_path`, tmpfs `size`), or when you want the type to be explicit. In practice: short by default, long when you need an option. Both can be mixed in the same list.

##### The top-level `volumes:` section

The `volumes:` at the root of the file (at the same level as `services:`) **declares named volumes**, the storage Docker creates and manages. A service's `volumes:` only **uses** mounts.

| Mount used by a service | Declare it at the top level? |
|---|---|
| Named volume (`db_data:/var/lib/mysql`) | **Yes**, otherwise: `service "db" refers to undefined volume db_data` |
| Bind mount (`./src:/app`) | No, the host path is not managed by Docker |
| Anonymous volume (`/tmp/cache`) | No |
| tmpfs | No |

When to use a named volume:

- **Persistent app data** (databases, uploads): it survives `docker compose down` and is only deleted by `docker compose down -v`.
- **Sharing data between services**: several services mount the same volume name.
- **Reusing a volume created outside Compose**: `external: true`. Compose won't create or delete it, and fails if it doesn't exist.
- **Fixed name**: Compose prefixes volumes with the project name (`myproject_db_data`); `name:` sets the exact name.
- **Driver / options**: `driver` and `driver_opts` (e.g. an NFS share).

```yaml
services:
  db:
    image: mysql:8.4
    volumes:
      - db_data:/var/lib/mysql                              # named volume → declared below
      - ./init.sql:/docker-entrypoint-initdb.d/init.sql:ro  # bind mount   → nothing to declare
  backup:
    image: alpine
    volumes:
      - db_data:/backup/db:ro                               # same volume, shared read-only
      - shared_assets:/assets                               # volume created outside Compose

volumes:
  db_data:                          # empty = default local driver, name "<project>_db_data"
  shared_assets:
    external: true                  # created beforehand with: docker volume create shared_assets
```

Rule of thumb: **if the left side of `:` starts with `.` or `/`, it's a bind mount; otherwise it's a volume name and must be listed under the top-level `volumes:`.**

> [Compose file reference: services.volumes](https://docs.docker.com/reference/compose-file/services/#volumes) · [top-level volumes](https://docs.docker.com/reference/compose-file/volumes/)

#### tmpfs mounts

A tmpfs mount stores files directly in the host machine's memory, ensuring the data is not written to disk. This storage is ephemeral: the data is lost when the container is stopped or restarted, or when the host is rebooted. tmpfs mounts do not persist data either on the Docker host or within the container's filesystem.

These mounts are suitable for scenarios requiring temporary, in-memory storage, such as caching intermediate data, handling sensitive information like credentials, or reducing disk I/O. Use tmpfs mounts only when the data does not need to persist beyond the current container session.

- **In RAM, never persisted**: the content disappears when the container stops. Nothing is written to the container's layer or to the host's disk, except that the kernel **can swap it out**, so don't count on tmpfs alone to keep secrets off the disk.
- **Linux only**, and **can't be shared** between containers (unlike volumes and bind mounts). There is no source: only a target path.
- **Counts against the container's memory limit** (`--memory`): filling a tmpfs can get the container OOM-killed. A big `size` does not raise the memory limit.
- **Default size**: no limit set = up to **50% of the host's RAM**. Always set a size.
- **Default mode**: `1777` (everyone can write, like `/tmp`).
- **Hides the container's content**: like a bind mount, it hides whatever the image had at that path.
- **Typical uses**: `/tmp` and caches of a read-only container (`--read-only`), session files, temporary secrets, heavy temporary I/O.

| | `--tmpfs` | `--mount type=tmpfs` |
|---|---|---|
| Syntax | `--tmpfs /path[:opt,opt...]` | `--mount type=tmpfs,dst=/path[,key=value...]` |
| Size | `size=64m` (units accepted) | `tmpfs-size=67108864` (bytes) |
| Mode | `mode=1770` | `tmpfs-mode=1770` |
| Other options | Many Linux mount flags: `ro`, `noexec`, `nosuid`, `nodev`, `uid=`, `gid=`, `nr_inodes=`… | Only size and mode |
| Swarm services | Not supported | Supported |

Rule of thumb: `--tmpfs` when you need flags like `noexec` or `uid`, `--mount` for Swarm or if you prefer the explicit style.

```bash
# Simple tmpfs on /app (both lines are equivalent, run only one)
docker run -d --name tmptest --tmpfs /app nginx
docker run -d --name tmptest --mount type=tmpfs,dst=/app nginx

# With size, mode and security flags
docker run -d --tmpfs /tmp:rw,noexec,nosuid,nodev,size=64m,mode=1777 nginx
docker run -d --mount type=tmpfs,dst=/tmp,tmpfs-size=67108864,tmpfs-mode=1777 nginx

# Read-only container + writable tmpfs where the app needs to write
docker run -d --read-only --tmpfs /tmp:size=64m --tmpfs /var/cache/nginx --tmpfs /var/run nginx

# Check
docker inspect -f '{{json .Mounts}}' tmptest       # --mount: "Type":"tmpfs"
docker inspect -f '{{json .HostConfig.Tmpfs}}' tmptest   # --tmpfs: {"/app":""}
docker exec tmptest df -h /app                    # filesystem "tmpfs", size limit
```

In Compose, use the service's `tmpfs:` key (short) or a `type: tmpfs` mount (long, see [Mounts in Compose](#mounts-in-compose-short-vs-long-syntax)):

```yaml
services:
  web:
    image: nginx
    read_only: true
    tmpfs:
      - /var/run                       # short: path only
      - /tmp:size=64m,mode=1777
    volumes:
      - type: tmpfs                    # long syntax
        target: /var/cache/nginx
        tmpfs:
          size: 67108864               # bytes
```

> [Full page: tmpfs mounts](https://docs.docker.com/engine/storage/tmpfs/)

#### Image mounts

An image mount makes the contents of another image available inside a container at a path you choose. The mounted image is read-only and isn't part of the container's own image, so you can bring in tools or assets from one image without rebuilding another.

Use image mounts when you need to consume files packaged as an image, such as mounting a tool-rich image to debug a minimal container, or sharing read-only assets across containers running different images. Image mounts require the containerd image store.

Image mounts are appropriate for the following types of use case:

- Debugging a minimal or hardened image that doesn't include a shell or common utilities. You can mount a tool-rich image, such as busybox, into the running container's namespace and run those tools without changing the original image. For a worked example, see Debug with Docker Hardened Images .

- Sharing read-only assets, such as datasets, models, or static content, that are distributed as an image and consumed by containers running a different image.

- Keeping application images small by packaging optional tooling in a separate image and mounting it only when needed.

- **What it does**: the filesystem of a *second* image appears at a path of your choice inside the container. Nothing is copied into the container's image or layer.
- **Requires the containerd image store** (default on fresh installs of Engine 29+, see [Docker Deamon : Container runtimes](#docker-deamon--container-runtimes)). With the legacy `overlay2` driver, image mounts are not available. Check with `docker info -f '{{ .Driver }}'`: `overlayfs` = containerd store, `overlay2` = legacy.
- **Always read-only**: the container can't write to it, and there's no `readonly` option to set.
- **`--mount` only**: there is **no `-v` equivalent**.
- **The source image must exist locally**: Docker doesn't pull it for you (`No such image: ...`). Run `docker pull` first.
- **Binaries must be compatible**: a dynamically linked binary needs the right libc in the *container*. A glibc tool (from `ubuntu`, `debian`) won't run in an Alpine (musl) container. Static binaries (e.g. `busybox:musl` in Alpine) or data-only images avoid the problem.
- **Hides the container's content** at the target path, like other mounts.

| Option | Meaning |
|---|---|
| `type=image` | Image mount |
| `source` / `src` | Image reference (`busybox`, `busybox:musl`…), must exist locally |
| `destination` / `dst` / `target` | Absolute path in the container |
| `image-subpath` | Mount only a directory of the image instead of its root (e.g. `bin`) |

```bash
# Mount busybox's tools into a container that has no debug tools
docker pull busybox:musl
docker run -d -it --name imgtest --mount type=image,src=busybox:musl,dst=/dbg alpine
docker exec imgtest /dbg/bin/echo "hello from busybox"

# Mount only the /bin directory of the image
docker run -d -it --name imgsub --mount type=image,src=busybox,dst=/tools,image-subpath=bin alpine

# Check: "Type":"image", "RW":false
docker inspect imgtest --format '{{ json .Mounts }}'

docker rm -fv imgtest imgsub
```

In Compose, only the long syntax works (`image.subpath` needs Compose ≥ 2.35):

```yaml
services:
  app:
    image: alpine
    volumes:
      - type: image
        source: busybox
        target: /tools
        image:
          subpath: bin                 # optional
```

> [Full page: Image mounts](https://docs.docker.com/engine/storage/image-mounts/)

#### Named pipes

Named pipes can be used for communication between the Docker host and a container. Common use case is to run a third-party tool inside of a container and connect to the Docker Engine API using a named pipe.

## Storage Drivers

A **storage driver** is the part of the daemon that stores **image layers** and each container's **writable layer** on disk, and stacks them into the single filesystem the container sees.

> [!WARNING]
> **This changed in Docker Engine 29.0.** On a **fresh install**, Docker uses the **containerd image store**: layers are handled by containerd **snapshotters** (`overlayfs` snapshotter) instead of Docker's classic storage drivers (`overlay2`). An **upgraded** install keeps `overlay2` until you migrate. The concepts below (layers, writable layer, copy-on-write) are the same in both cases; only where and how the files are stored on disk differs.
>
> ```bash
> docker info -f '{{ .Driver }}'     # overlayfs = containerd image store | overlay2 = classic driver
> docker info | grep -A3 'Storage Driver'
> ```

### Storage drivers versus Docker volumes

| | Writable layer (storage driver) | Volume / bind mount |
|---|---|---|
| Lifetime | Deleted with the container | Independent of the container |
| Write performance | Slower than native (copy-on-write) | Native filesystem speed |
| Sharing between containers | No | Yes |
| Good for | Small temporary runtime files | Databases, logs, uploads, anything write-heavy or that must survive |

**Rule:** never let an app write a lot of data into its container layer. Put that path on a volume.

### Images and layers

An image is a **stack of read-only layers**. Each Dockerfile instruction that **changes the filesystem** (`FROM`, `COPY`, `ADD`, `RUN`) creates a layer. Instructions that only set metadata (`LABEL`, `CMD`, `ENV`, `EXPOSE`…) don't.

```dockerfile
FROM ubuntu:22.04                # layer 1: base image
LABEL org.opencontainers.image.authors="org@example.com"   # metadata, no layer
COPY . /app                      # layer 2
RUN make /app                    # layer 3
RUN rm -r $HOME/.cache           # layer 4: hides the files, does NOT shrink the image
CMD python /app/app.py           # metadata, no layer
```

> [!IMPORTANT]
> Deleting a file in a later layer only **hides** it: the file is still stored in the earlier layer, so the image is no smaller. Create and delete temporary files **in the same `RUN`** (`RUN make /app && rm -r $HOME/.cache`), or use a multi-stage build.

When a container starts, Docker adds a thin **writable layer** on top:

```
┌──────────────────────────────┐
│ Container layer (read-write) │  ← unique per container, deleted with it
├──────────────────────────────┤
│ RUN rm -r $HOME/.cache       │
│ RUN make /app                │  ← image layers (read-only)
│ COPY . /app                  │    shared by every container
│ ubuntu:22.04                 │    and every image that uses them
└──────────────────────────────┘
```

- **Image = read-only layers. Container = image + one writable layer.** That's the only difference.
- **Layers are shared**: 10 containers from the same image store the image once. Two images built `FROM` the same base share the base's layers on disk, and on push/pull.

```bash
docker image history nginx                                     # one line per layer (with its size)
docker image inspect -f '{{json .RootFS.Layers}}' nginx        # layer digests: identical = shared
```

### Container size on disk

```bash
docker ps --size          # or -s
# SIZE: 5B (virtual 7.75MB)
```

- **size**: data in the container's **writable layer** only.
- **virtual**: image layers + writable layer. Containers from the same image share the image, so **don't add up virtual sizes**.
- Not included: logs, volumes, bind mounts, container config files.
- Overall view: `docker system df` (and `docker system df -v` per image/container/volume).

### Copy-on-write (CoW)

Image layers are never modified. When a container **reads** a file, it reads it directly from the lowest layer that has it, with no copy. The first time it **modifies** a file that belongs to an image layer:

1. The driver searches the layers from top to bottom for the file.
2. **copy_up**: it copies the *whole* file into the writable layer.
3. The write goes to that copy, which now hides the original.

**Deleting** a file from an image layer doesn't free anything either: the driver adds a *whiteout* marker in the writable layer that hides it.

Consequences:

- **Fast start, little disk**: starting a container only creates an empty writable layer.
- **First write is expensive**: modifying 1 byte of a 1 GB file copies 1 GB. Even a metadata change (`chmod`, `chown`) can trigger a copy_up. The cost is paid once per file.
- **Bad for write-heavy apps** (databases): use a volume, which bypasses CoW entirely.
- Many layers and deep directory trees make lookups and copy_up slower.

### Available drivers

| Driver | Status | When to use |
|---|---|---|
| containerd snapshotters (`overlayfs`) | **Default on fresh installs since Engine 29.0** | Default; needed for multi-platform images, attestations, image mounts, lazy pulling |
| `overlay2` | Classic default (before 29.0 / upgraded installs) | Most compatible and stable classic driver, no setup needed. Backing filesystem: `ext4`, or `xfs` with `ftype=1` |
| `fuse-overlayfs` | Niche | Rootless Docker on kernels older than 5.11 only |
| `btrfs`, `zfs` | Advanced | Snapshots and block-level CoW, but need that filesystem under `/var/lib/docker` and more maintenance |
| `vfs` | Testing only | No CoW: each container gets a full copy of the image. Slow and huge |
| `windowsfilter` | Windows only | The only driver on Windows hosts |

> [!WARNING]
> - **`aufs`, `devicemapper` and the legacy `overlay` (v1) drivers have been removed** from Docker Engine. Old tutorials using them no longer work; use `overlay2` or the containerd image store.
> - **Changing the storage driver (or switching to/from the containerd image store) makes all existing images and containers invisible**, because the new backend can't read the old layers. They come back if you switch back, but whatever you created in the meantime disappears instead. Push or save (`docker save`) what you need first.
> - Docker Desktop and rootless mode manage this themselves: don't change the driver there.

### Selecting a storage driver

**Short answer: keep the default.** On a fresh Engine 29+ install that's the containerd image store; on a classic setup it's `overlay2`. Change only if you have a specific need, and test with your real workload on equivalent hardware.

How Docker picks the driver:

- If none is configured, Docker chooses automatically from a **priority list**, keeping the first driver that works with your kernel and the filesystem under `/var/lib/docker`.
- You can force one in `/etc/docker/daemon.json`. If that driver isn't supported by the kernel or the filesystem, **the daemon refuses to start**.

What each driver needs underneath (the **backing filesystem**, i.e. the filesystem of `/var/lib/docker`):

| Driver | Supported backing filesystems |
|---|---|
| `overlay2` (and containerd `overlayfs`) | `ext4`, `xfs` **with `ftype=1`**, `btrfs`… |
| `fuse-overlayfs` | Any |
| `btrfs` | `btrfs` only |
| `zfs` | `zfs` only |
| `vfs` | Any |

Recommended classic driver per distribution: **`overlay2` everywhere** (Ubuntu, Debian, RHEL/Rocky/CentOS, Fedora, SLES). Alternatives such as `zfs` or `vfs` work, but at your own risk: Docker gives lower priority to issues with non-recommended drivers.

How to choose when you do need something else:

| Need | Choice | Trade-off |
|---|---|---|
| General use, maximum stability | `overlay2` / containerd | Works on file level: a modified file is copied whole, so the writable layer can grow under heavy writes |
| Write-heavy containers, snapshots | `btrfs` or `zfs` | Work on block level (only changed blocks are copied), but use more memory and need that filesystem set up and maintained. Still slower than a volume |
| Many containers on a dense host (PaaS) | `zfs` | Same as above |
| No CoW filesystem available, debugging | `vfs` | Full copy of the image per container: never in production |
| Shared SAN/NAS storage | Depends | Follow the storage vendor's best practices |

```bash
# Check the current driver and its backing filesystem
docker info | grep -A3 'Storage Driver'          # Storage Driver: overlay2 / Backing Filesystem: xfs
xfs_info /var/lib/docker | grep ftype            # must be ftype=1 for overlay2 (Rocky 9: XFS by default)
df -T /var/lib/docker                            # filesystem type under /var/lib/docker
```

Set it in `/etc/docker/daemon.json`, with **one** of these two options:

```json
{ "storage-driver": "overlay2" }
```

```json
{ "features": { "containerd-snapshotter": true } }
```

```bash
sudo systemctl restart docker
docker info -f '{{ .Driver }}'                   # check it took effect
```

> [!CAUTION]
> Re-read the warning above before restarting: after a driver change, **existing images and containers disappear from `docker images` / `docker ps -a`** until you switch back. On Docker Desktop and in rootless mode, this setting isn't supported or the table above doesn't apply.

> [Full page: Storage drivers](https://docs.docker.com/engine/storage/drivers/) · [Select a storage driver](https://docs.docker.com/engine/storage/drivers/select-storage-driver/)

## Networking Overview

Container networking refers to the ability for containers to connect to and communicate with each other, and with non-Docker network services. Containers have networking enabled by default, and they can make outgoing connections. A container has no information about what kind of network it's attached to, or whether its network peers are also Docker containers. A container only sees a network interface with an IP address, a gateway, a routing table, DNS services, and other networking details.

On Linux, a fresh Docker Engine has one built-in network, the **default bridge** (`bridge`, `docker0`, `172.17.0.0/16`). A container started without `--network` joins it and reaches the Internet through **NAT (masquerading)**, with nothing to configure:

```bash
docker run --rm -ti busybox ping -c1 docker.com
```

### Default bridge vs user-defined networks

| | Default `bridge` | User-defined network (`docker network create`) |
|---|---|---|
| Reach other containers by IP | Yes | Yes |
| Reach other containers **by name** | **No** | **Yes**, via the embedded DNS |
| DNS used by containers | Copy of the host's `/etc/resolv.conf` | Docker's embedded DNS server `127.0.0.11` |
| Isolation | Every container that didn't ask for a network ends up together | Only the containers you attached |
| Attach / detach a running container | No | Yes (`docker network connect` / `disconnect`) |

**Rule:** always create a network per application (Compose does it for you) instead of relying on the default bridge.

```bash
docker network create -d bridge my-net          # -d bridge is the default driver
docker run -d --name db --network my-net redis
docker run --rm -it --network my-net busybox ping -c1 db   # resolved by name
```

### Container-to-container communication in practice

- A client reaches another container with **its name and its *container* port**: `mongo-db:27017`, `db:3306`, `http://api:8080`. The host port from `-p` plays no role inside a Docker network.
- So **a database used only by other containers doesn't need `-p` at all**. Publish only what a human or an outside client must reach (e.g. the admin UI), and keep the database private to the network.
- Both containers must be on the **same user-defined network**: create the network first, then pass `--network` to **every** container (or `docker network connect` it afterwards).

```bash
docker network create appnet
docker run -d --name db  --network appnet mongo:7                   # no -p: only reachable inside appnet
docker run -d --name web --network appnet -p 8080:8081 \
  -e ME_CONFIG_MONGODB_SERVER=db mongo-express                       # client uses the name "db"

# Test name resolution and connectivity from inside a container
docker run --rm --network appnet busybox nslookup db                 # → IP of "db"
docker run --rm --network appnet busybox ping -c2 db
docker exec web getent hosts db                                      # works in most images (no ping needed)
docker run --rm --network appnet nicolaka/netshoot nc -zv db 27017   # is the port open?

docker network inspect appnet -f '{{range .Containers}}{{.Name}} {{.IPv4Address}}{{println}}{{end}}'
```

If the name doesn't resolve (`bad address`, `ENOTFOUND`, `getaddrinfo`): the two containers are not on the same user-defined network, or the name is misspelled. If it resolves but the connection is refused: the service isn't ready yet, or it listens on another port.

> [!NOTE]
> **How the deprecated `--link` worked:** `--link db` only wrote a line for `db` into the *client's* `/etc/hosts`, one direction only, on the default bridge, and the entry went stale if `db` was recreated with a new IP. User-defined networks replace it with real DNS that works in both directions and follows IP changes.

### Network drivers

| Driver | What it does | Typical use |
|---|---|---|
| `bridge` | **Default.** Private virtual network on the host, NAT to the outside | Containers on a single host |
| `host` | No network isolation: the container uses the host's network stack directly | Max network performance, or an app that must see the host's interfaces. `-p` is ignored |
| `none` | Completely isolated: loopback only | Batch jobs that need no network, security |
| `overlay` | Connects several Docker daemons together (Swarm) | Multi-host services (see Swarm lab) |
| `ipvlan` | Containers get addresses on an **external** network / VLAN, sharing the host's MAC address | Integration with existing VLANs |
| `macvlan` | Each container gets its **own MAC address** and appears as a physical device on the host's LAN | Legacy apps that expect to be directly on the LAN |

Each driver has its own page with options: [bridge](https://docs.docker.com/engine/network/drivers/bridge/), [host](https://docs.docker.com/engine/network/drivers/host/), [none](https://docs.docker.com/engine/network/drivers/none/), [overlay](https://docs.docker.com/engine/network/drivers/overlay/), [ipvlan](https://docs.docker.com/engine/network/drivers/ipvlan/), [macvlan](https://docs.docker.com/engine/network/drivers/macvlan/). Windows containers use a different set of drivers.

### Connecting a container to several networks

A container can be on several networks at once, like a machine with several network cards. Example: a frontend on a network with Internet access **and** on an `--internal` network (no outside access) shared with its backend.

- Traffic to an address on a network the container is attached to goes **directly** through that network; everything else goes through the **default gateway**.
- Docker chooses that default gateway, and **the choice can change** when the container's connections change. To make it deterministic, give a network a higher **`gw-priority`** (default `0`; the highest wins).

```bash
docker network create frontend
docker network create --internal backend         # no route to the outside
docker run -d --name app --network frontend --network backend myapp   # --network can be repeated
docker network connect anet2 app                 # attach a running container
docker network disconnect anet2 app

# Force "gwnet" to be the default gateway
docker run --network name=gwnet,gw-priority=1 --network anet1 --name myctr myimage
```

### Sharing another container's network: `--network container:<name>`

The new container **joins the network namespace** of an existing one: same interfaces, same IP, same `localhost`. That's how Kubernetes pods work (sidecars).

```bash
docker run -d --name redis redis --bind 127.0.0.1                 # listens on localhost only
docker run --rm -it --network container:redis redis redis-cli -h 127.0.0.1   # reaches it via localhost
```

Since the network belongs to the other container, these flags are **not allowed** in this mode: `--add-host`, `--hostname`, `--dns`, `--dns-search`, `--dns-option`, `--mac-address`, `--publish`, `--publish-all`, `--expose`.

### Published ports

On a bridge network, a container's ports are reachable **from the host and from containers on the same network** only. To make a port reachable from outside the host (or from containers on other networks), **publish** it with `-p` / `--publish`:

| Flag | Meaning |
|---|---|
| `-p 8080:80` | Host port 8080 (all interfaces, IPv4 and IPv6) → container port 80/tcp |
| `-p 127.0.0.1:8080:80` | Only reachable from the host itself |
| `-p 192.168.56.11:8080:80` | Only on that host IP |
| `-p 8080:80/udp` | UDP instead of TCP |
| `-p 8080:80/tcp -p 8080:80/udp` | Both TCP and UDP (e.g. DNS) |
| `-p 127.0.0.1:8080:80 -p '[::1]:8080:80'` | Host only, on IPv4 **and** IPv6 loopback |
| `-p 8000-8010:8000-8010` | A range of ports |
| `-p 80` | Container port 80 → a random free host port |
| `-P` | Publish every port declared with `EXPOSE` in the image, on random host ports |

```bash
docker port web                                  # show the mappings of a container
```

> [!WARNING]
> - **`-p 8080:80` listens on all interfaces (`0.0.0.0` and `::`)**: the service is reachable by anyone who can reach the host. For a database or an admin UI, bind to `127.0.0.1`.
> - **Docker writes its own firewall rules** (iptables/nftables): a published port is reachable even if your host firewall (`ufw`, `firewalld`) doesn't open it. Don't count on the host firewall to hide a published port; publish only what must be public.
> - `EXPOSE` in a Dockerfile **publishes nothing**: it's documentation (and what `-P` uses).

#### How port publishing works

- By default, Docker **blocks** access to container ports that are not published (IPv4 and IPv6).
- Publishing a port creates **firewall rules on the host** that do **NAT/PAT**: traffic arriving on `host:8080` is redirected to `container:80`.
- In the other direction, **outgoing** connections from containers are **masqueraded**: the outside world sees the host's IP, not the container's.
- If the host has IPv6 but the network is IPv4-only, a mapping without a host IP (`-p 8080:80`) still answers on the host's IPv6 addresses and forwards to the container's IPv4 (thanks to the userland proxy, on by default).

> [!WARNING]
> **Engine < 28.0:** a port published on `127.0.0.1` could still be reached by **other machines on the same LAN segment** (same switch), see [moby#45610](https://github.com/moby/moby/issues/45610). Since 28.0, `127.0.0.1` really means "this host only". Check your version with `docker version` before relying on it.

#### Changing the default bind address

The **bind address** is the host IP address a published port listens on. It's the optional first part of `-p`:

```
-p [HOST_IP:]HOST_PORT:CONTAINER_PORT
     └─ bind address
```

When you don't write it, Docker uses the **default bind address**: out of the box, `0.0.0.0` and `::`, meaning **every** IPv4 and IPv6 address of the host.

Example: a server with three addresses, `127.0.0.1` (loopback), `10.0.0.5` (private office LAN) and `203.0.113.20` (public Internet):

| Flag | Listens on | Reachable from |
|---|---|---|
| `-p 8080:80` | `0.0.0.0:8080` and `[::]:8080` | Everyone: the server itself, the office LAN **and the Internet** |
| `-p 10.0.0.5:8080:80` | `10.0.0.5:8080` | The office LAN (and the server itself through that IP) |
| `-p 127.0.0.1:8080:80` | `127.0.0.1:8080` | Only processes running on the server (or through an SSH tunnel) |

```bash
docker run -d --name pub  -p 8080:80 nginx
docker run -d --name priv -p 127.0.0.1:8081:80 nginx
sudo ss -tlnp | grep -E ':808[01]'
# 0.0.0.0:8080     ... docker-proxy
# [::]:8080        ... docker-proxy
# 127.0.0.1:8081   ... docker-proxy
```

The risk: with the default `0.0.0.0`, **forgetting the IP makes the port public**. A `-p 5432:5432` on a PostgreSQL container on that server exposes the database to the Internet, even if the server's firewall doesn't allow port 5432 (see the warning above).

Instead of writing `127.0.0.1:` in every `-p`, make localhost the default so that `-p 8080:80` is private unless you give an explicit IP:

| Scope | How |
|---|---|
| Default `bridge` | `"ip": "127.0.0.1"` in `/etc/docker/daemon.json` (or `dockerd --ip`), then restart |
| One user-defined network | `docker network create -o "com.docker.network.bridge.host_binding_ipv4=127.0.0.1" mybridge` (an IPv6 address works too, despite the name) |
| All user-defined bridge networks | `default-network-opts` in `daemon.json` (below) |

**Step by step** (on the Docker host):

1. **Edit the daemon config.** The file may not exist yet; if it does, keep its existing keys and add these ones:

   ```bash
   sudo cat /etc/docker/daemon.json
   sudo nano /etc/docker/daemon.json
   ```

   ```json
   {
     "ip": "127.0.0.1",
     "default-network-opts": {
       "bridge": { "com.docker.network.bridge.host_binding_ipv4": "127.0.0.1" }
     }
   }
   ```

   `"ip"` covers the default `bridge` (a plain `docker run -p …`); `default-network-opts` covers user-defined bridge networks, **including the ones Compose creates**.

2. **Validate, then restart.** An invalid `daemon.json` prevents the daemon from starting.

   ```bash
   sudo dockerd --validate --config-file /etc/docker/daemon.json   # "configuration OK"
   sudo systemctl restart docker
   sudo journalctl -u docker -n 20                                  # if it fails to start
   ```

3. **Recreate existing containers and networks.** The bind address is fixed when they're created, so the new default only applies to new ones:

   ```bash
   docker rm -f web && docker run -d --name web -p 8080:80 nginx    # containers
   docker compose down && docker compose up -d                       # Compose project (recreates its network)
   docker network rm my-net && docker network create my-net          # networks created by hand
   ```

4. **Check.**

   ```bash
   docker run -d --name t1 -p 8080:80 nginx
   sudo ss -tlnp | grep 8080          # 127.0.0.1:8080 → private by default

   docker run -d --name t2 -p 0.0.0.0:8081:80 nginx
   sudo ss -tlnp | grep 8081          # 0.0.0.0:8081 → public because the IP is explicit
   docker rm -f t1 t2
   ```

From then on, a port is public only if you write its IP: `-p 0.0.0.0:8080:80` or `-p 10.0.0.5:8080:80`.

> [!NOTE]
> - This has **no effect on Swarm services**: they are always published on `0.0.0.0`.
> - Don't use it on a machine whose services you reach **from another computer** (e.g. a test VM or a home server you browse from your laptop): every `-p` would then need an explicit `0.0.0.0:` or LAN IP.

#### Gateway modes: NAT or direct routing

A bridge network's **gateway mode** decides how containers are reached from outside. It's set per network and per IP family with `-o com.docker.network.bridge.gateway_mode_ipv4=<mode>` / `gateway_mode_ipv6=<mode>`:

| Mode | Incoming traffic | Outgoing traffic | When to use |
|---|---|---|---|
| `nat` (**default**) | Only published ports, through **host IP:host port** | Masqueraded behind the host IP | Almost always |
| `routed` | Only published ports, reached **directly on the container's IP** (no NAT, the host port in `-p` is ignored) | Keeps the container's IP | IPv6 with public/routable addresses, when your routers have a route to the container subnet |
| `nat-unprotected` | Like `nat`, but **every** container port is reachable by direct routing, with no filtering | Masqueraded | Only for compatibility with the old behaviour, avoid |
| `isolated` | No IP on the bridge at all: even the host can't talk to the containers | None | Only with `--internal` networks, for full isolation |

- **Direct routing** = a remote machine sends packets straight to the container's IP (via a static route or BGP pointing at the Docker host) instead of going through a host port.
- By default, Docker **refuses** direct routing to container IPs from outside. To allow it: `"allow-direct-routing": true` in `daemon.json` (all bridge networks), or `-o com.docker.network.bridge.trusted_host_interfaces="eth3"` on one network (only through those host interfaces).
- In `nat` mode, a port published on one specific host IP can still be reached through the host's **other** interfaces if IP forwarding is on and a remote machine routes to that IP. Don't treat "published on IP X" as a firewall.

```bash
# IPv6 routed (container reachable on its own public IPv6), IPv4 stays NAT
docker network create --ipv6 --subnet 2001:db8::/64 -o com.docker.network.bridge.gateway_mode_ipv6=routed mynet
docker run --network mynet -p 8080:80 myimage
#   IPv4: host:8080 → container:80 (NAT)    IPv6: [container IP]:80 directly, no host port
docker run --network mynet -p '[::]::80' myimage   # publish for IPv6 only
```

#### Outgoing traffic: masquerade or SNAT

- **Masquerade** (default): outgoing packets take the address of whichever host interface they leave through.
- Disable it on a user-defined bridge with `-o com.docker.network.bridge.enable_ip_masquerade=false` (then your network must route the container subnet).
- Force a **fixed source address** (SNAT) with `-o com.docker.network.host_ipv4=<host IP>` / `com.docker.network.host_ipv6=<host IP>`; masquerade must stay enabled for this to apply.

```bash
docker port web                                   # host ↔ container port mappings
docker inspect -f '{{json .NetworkSettings.Ports}}' web
sudo ss -tlnp | grep 8080                         # what is listening on the host, and on which address
```

> [Full page: Port publishing and mapping](https://docs.docker.com/engine/network/port-publishing/)

### IP addresses and hostname

- A container gets **one IP per network** it's attached to, taken from that network's subnet. IPv4 is on by default (`--ipv4=false` disables it); IPv6 must be enabled per network with `--ipv6`.
- Subnets are allocated **automatically** from the daemon's `default-address-pools`, avoiding ranges already used on the host. You can also set one explicitly.
- `--ip` / `--ip6`: choose the container's address on a network (on a user-defined network with an explicit subnet).
- **Hostname** = the container ID by default; change it with `--hostname`.
- **Aliases**: extra DNS names for the container on a given network (`--network-alias` on `docker run`, `--alias` on `docker network connect`). Several containers can share an alias: DNS then returns all their IPs (simple round-robin).

```bash
docker network create --subnet 192.0.2.0/24 --gateway 192.0.2.1 mynet
docker network create --ipv6 --subnet 192.0.2.0/24 --subnet 2001:db8::/64 dualnet
docker network create --ipv6 --ipv4=false v6net                     # IPv6-only

docker run -d --name web --network mynet --ip 192.0.2.10 --hostname web01 nginx
docker run -d --network mynet --network-alias search elasticsearch:8.15.0
docker network connect --alias api mynet other_container

docker network inspect mynet                     # subnet, gateway, attached containers and their IPs
```

If Docker's ranges collide with your LAN or VPN (e.g. a `172.17.x.x` company network), change the pools in `/etc/docker/daemon.json`, then restart the daemon:

```json
{ "default-address-pools": [ { "base": "10.100.0.0/16", "size": 24 } ] }
```

`base` = range to allocate from, `size` = prefix length of each network: here 256 networks of 256 addresses.

> [!NOTE]
> **Docker 29.0+:** `--subnet` accepts an unspecified address (`--subnet 0.0.0.0/24`, `--subnet ::/56`) meaning "pick a free subnet of this size". Networks created this way **become unusable if you downgrade** below 29.0, until you recreate them.

### DNS

- **Default bridge**: the container gets a **copy of the host's `/etc/resolv.conf`**.
- **User-defined networks**: the container uses Docker's **embedded DNS server at `127.0.0.11`**. It answers container names and aliases, and forwards everything else to the host's DNS servers. It has no IPv6 address, but `127.0.0.11` works even in IPv6-only containers. If an app needs an explicit DNS server address, give it `127.0.0.11`.
- With several upstream servers, the embedded DNS asks them **in order** and stops at the first success **or `NXDOMAIN`** (on the default bridge, the behaviour depends on the container's resolver).

| Flag (`docker run` / `create`) | Effect |
|---|---|
| `--dns 1.1.1.1` | Use this DNS server (repeatable). `--dns 127.0.0.1` means the *container's* own loopback |
| `--dns-search example.com` | Search domain for short names (repeatable) |
| `--dns-option ndots:2` | resolv.conf option |
| `--hostname web01` | Container hostname |
| `--add-host db.local:192.0.2.5` | Add a line to the container's `/etc/hosts` |
| `--add-host host.docker.internal:host-gateway` | Name that resolves to the host (useful to reach a service running on the host) |

The container's `/etc/hosts` contains its own hostname, `localhost` and a few standard entries. It does **not** inherit the host's `/etc/hosts`.

```bash
docker run --rm --network my-net busybox cat /etc/resolv.conf     # nameserver 127.0.0.11
docker run --rm busybox cat /etc/resolv.conf                       # copy of the host's
docker run --rm --dns 1.1.1.1 --add-host db.local:192.0.2.5 busybox sh -c 'cat /etc/resolv.conf /etc/hosts'
```

### Networking commands

```bash
docker network ls                                # list networks (bridge, host, none + yours)
docker network create [-d driver] [--subnet ...] [--internal] name
docker network inspect name                      # config + attached containers
docker network connect / disconnect name ctr     # attach / detach a running container
docker network rm name                           # fails if containers are still attached
docker network prune                             # remove unused networks
docker inspect -f '{{json .NetworkSettings.Networks}}' ctr   # networks and IPs of a container
```

> [Full page: Networking overview](https://docs.docker.com/engine/network/)

### CA certificates (HTTPS-inspecting proxy)

**The problem:** many companies use a proxy that **inspects HTTPS traffic** (a "man-in-the-middle" proxy). It decrypts each connection and re-encrypts it with a certificate signed by the **company's own root CA**. Anything that doesn't trust that CA fails with errors like `x509: certificate signed by unknown authority` or `SSL certificate problem: unable to get local issuer certificate`.

Two different places must trust the CA, for two different reasons:

| Where | What it fixes |
|---|---|
| **The host** (where `dockerd` runs) | `docker pull`, `docker push`, `docker login`, which are made by the daemon |
| **The images / containers** | Everything the app does inside the container: `apt-get`, `pip`, `npm`, `curl`, API calls… |

The two are independent: a container **does not** inherit the host's trusted CAs, because it has its own filesystem with its own CA bundle.

> [!CAUTION]
> A container that trusts a MITM CA lets whoever holds that CA's key read and alter its HTTPS traffic. If that key leaks, attackers can intercept data or impersonate any service. Only add a CA your security team provides, and keep images containing it **internal** (don't publish them on a public registry).

#### On the host

- **Docker Desktop (macOS / Windows):** add the CA to the OS trust store (Keychain Access → *System* → *Always Trust*; on Windows, `mmc.exe` → *Certificates (Local Computer)* → *Trusted Root Certification Authorities* → *Import*), then restart Docker Desktop.
- **Linux:** add it to the distribution's trust store, then **restart the daemon**, which loads the system CAs at startup:

```bash
# Debian / Ubuntu
sudo cp corp-ca.crt /usr/local/share/ca-certificates/
sudo update-ca-certificates

# RHEL / Rocky / Fedora
sudo cp corp-ca.crt /etc/pki/ca-trust/source/anchors/
sudo update-ca-trust

sudo systemctl restart docker
docker pull alpine                    # should now work through the proxy
```

#### In images (build time): the permanent fix

Every container started from the image trusts the CA. The file **must end in `.crt`** and be in PEM format. Convert a DER certificate first: `openssl x509 -in cacert.der -inform DER -out corp-ca.crt`.

```dockerfile
# Debian / Ubuntu based images
RUN apt-get update && apt-get install -y ca-certificates
COPY corp-ca.crt /usr/local/share/ca-certificates/
RUN update-ca-certificates
```

```dockerfile
# Alpine based images
RUN apk add --no-cache ca-certificates
COPY corp-ca.crt /usr/local/share/ca-certificates/
RUN update-ca-certificates
```

```dockerfile
# RHEL / UBI / Fedora based images
COPY corp-ca.crt /etc/pki/ca-trust/source/anchors/
RUN update-ca-trust
```

> [!TIP]
> Copy the CA **before** the first `RUN` that downloads anything (`apt-get install`, `pip install`…), otherwise that step fails behind the proxy. Installing `ca-certificates` itself usually works, because Debian/Ubuntu repositories are reached over plain HTTP by default, which the proxy doesn't break.

#### In a running container (runtime): temporary fix

Useful for testing or debugging, but **lost when the container is recreated**:

```bash
docker cp corp-ca.crt <container>:/tmp/
docker exec -it <container> sh
# inside the container (Debian/Ubuntu):
apt-get update && apt-get install -y ca-certificates
cp /tmp/corp-ca.crt /usr/local/share/ca-certificates/corp-ca.crt
update-ca-certificates                # "1 added, 0 removed; done."
curl https://example.com              # should work without -k
```

Without rebuilding, you can also bind-mount the host's whole CA bundle **read-only**, if host and container use the same layout (e.g. both Debian/Ubuntu):

```bash
docker run --rm -v /etc/ssl/certs/ca-certificates.crt:/etc/ssl/certs/ca-certificates.crt:ro alpine/curl https://example.com
```

#### Languages that ignore the system store

Some runtimes ship their own CA list, so updating the OS store isn't enough. Point them to the CA with an environment variable (`ENV` in the Dockerfile, or `-e` at run time):

| Runtime | Setting |
|---|---|
| Node.js | `NODE_EXTRA_CA_CERTS=/usr/local/share/ca-certificates/corp-ca.crt` (added to Node's built-in list) |
| Python `requests` / `pip` | `REQUESTS_CA_BUNDLE=/etc/ssl/certs/ca-certificates.crt`, `PIP_CERT=...` (*replaces* the bundle: point to the full system bundle, not just your CA) |
| OpenSSL-based tools, Go, Ruby… | `SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt` |
| Java | Import into the JVM truststore: `keytool -importcert -cacerts -storepass changeit -noprompt -alias corp -file corp-ca.crt` |

#### Not the same thing: private registry certificates

To pull from a **private registry** using a self-signed or internal certificate (without a proxy), you don't need the system store: put its CA in `/etc/docker/certs.d/<registry-host>:<port>/ca.crt` on the host. Docker picks it up for that registry only, without a restart.

> [Full page: Use CA certificates with Docker](https://docs.docker.com/engine/network/ca-certs/)
