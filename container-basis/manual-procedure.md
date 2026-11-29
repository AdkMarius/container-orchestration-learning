# Créer un conteneur « à la main »

Refaire, avec des commandes shell, ce que fait `main.go` : namespaces UTS, PID et mount, `chroot` sur un rootfs Alpine, `/proc` dédié et limite cgroup v2 sur le nombre de processus.

> À exécuter **dans la VM** (`vagrant ssh`), pas sur l'hôte. Rocky Linux 9, cgroups v2.

## Correspondance code ↔ commandes

| `main.go` | À la main |
|---|---|
| `os.Mkdir` + écriture de `pids.max` | `mkdir` + `echo 20 > pids.max` |
| écriture de `cgroup.procs` | `echo $$ > cgroup.procs` |
| `Cloneflags: CLONE_NEWUTS \| CLONE_NEWPID \| CLONE_NEWNS` | `unshare --uts --pid --mount` |
| relancer `/proc/self/exe child` | `--fork` |
| `Unshareflags: syscall.CLONE_NEWNS` (Go remonte alors `/` en `MS_REC \| MS_PRIVATE`) | `--propagation private` |
| `Chroot` + `Chdir("/")` | `chroot` |
| `Sethostname` | `hostname` |
| `Mount("proc", "proc", "proc", 0, "")` | `mount -t proc proc /proc` |

## 0. Préparer le rootfs (une seule fois)

```bash
mkdir -p ~/containers/ct1
curl -L https://dl-cdn.alpinelinux.org/alpine/v3.20/releases/x86_64/alpine-minirootfs-3.20.3-x86_64.tar.gz \
  | tar -xz -C ~/containers/ct1
```

Copier `/bin` de l'hôte ne suffit pas : les binaires sont liés dynamiquement et ont besoin de `/lib64/ld-linux-x86-64.so.2` et des bibliothèques (`ldd /bin/bash`). Sans elles, l'exécution échoue avec `no such file or directory`. Alpine fournit un système de fichiers complet et cohérent. Il n'a pas bash, on utilise donc `/bin/sh` (busybox).

## 1. Vérifier les cgroups v2

```bash
stat -fc %T /sys/fs/cgroup                  # cgroup2fs → v2
cat /sys/fs/cgroup/cgroup.subtree_control   # doit contenir "pids"
```

En v2, il n'y a **pas** de dossier `/sys/fs/cgroup/pids/` : c'est l'organisation v1. On crée un seul dossier par conteneur, et le noyau le remplit avec les fichiers des contrôleurs (`pids.max`, `memory.max`…).

## 2. Créer et configurer le cgroup

```bash
sudo mkdir /sys/fs/cgroup/manuel
ls /sys/fs/cgroup/manuel                    # fichiers créés par le noyau
echo 20 | sudo tee /sys/fs/cgroup/manuel/pids.max
```

## 3. Entrer dans le cgroup

```bash
sudo -s
echo $$ > /sys/fs/cgroup/manuel/cgroup.procs
```

Le shell root rejoint le cgroup, et tous ses descendants (dont le futur conteneur) en héritent.

## 4. Créer les namespaces et faire le chroot

```bash
unshare --uts --pid --mount --fork --propagation private \
  chroot /home/vagrant/containers/ct1 /bin/sh
```

- `--uts` : hostname isolé.
- `--pid` : nouvel arbre de PID.
- `--mount` : table de montages propre au conteneur.
- `--fork` : `unshare` lui-même reste dans l'ancien namespace PID, seuls ses **enfants** entrent dans le nouveau (le premier devient PID 1). C'est pour la même raison que `main.go` se relance via `/proc/self/exe child`.
- `--propagation private` : empêche les montages du conteneur de se propager vers l'hôte. Sur Rocky 9, systemd rend les montages `shared` par défaut.

## 5. Dans le conteneur

```sh
hostname marius && hostname     # n'affecte pas l'hôte
ps                              # tableau vide : /proc n'est pas monté
mount -t proc proc /proc
ps                              # sh en PID 1, puis ps
```

`procfs` est un pseudo-système de fichiers : rien n'est stocké, le noyau génère le contenu à la lecture. Ce n'est **pas** le `/proc` de l'hôte : c'est une nouvelle instance, qui montre les processus du namespace PID de celui qui l'a montée.

Tester la limite du cgroup :

```sh
for i in $(seq 30); do sleep 100 & done
# → can't fork: Resource temporarily unavailable, après ~20 processus
```

## 6. Observer depuis l'hôte (second terminal)

```bash
cat /sys/fs/cgroup/manuel/cgroup.procs      # PID réels vus de l'hôte
cat /sys/fs/cgroup/manuel/pids.current      # plafonne à 20
sudo lsns -t pid -t uts -t mnt              # les nouveaux namespaces
PID=$(pgrep -f "chroot /home/vagrant/containers/ct1" | head -1)
sudo ls -l /proc/$PID/ns                    # identifiants ≠ ceux de /proc/self/ns
```

Le même processus a deux numéros : `1` dans le conteneur, un PID normal (ex. 12345) côté hôte.

Entrer dans le conteneur, l'équivalent de `docker exec` :

```bash
sudo nsenter -t <PID_du_sh> --uts --pid --mount --root --wd /bin/sh
```

`<PID_du_sh>` est le PID côté hôte du `sh` du conteneur (`pgrep -n sh`, ou voir `cgroup.procs`).

## 7. Nettoyage

```sh
exit    # quitte le conteneur ; le /proc monté disparaît avec le mount namespace
exit    # quitte le shell root, qui était encore dans le cgroup
```

```bash
sudo rmdir /sys/fs/cgroup/manuel
```

Un cgroup se supprime avec `rmdir`, et seulement quand il ne contient plus de processus. Si le shell root n'a pas été quitté, la commande échoue avec `Device or resource busy`. `rm -rf` ne fonctionne pas.

## Erreurs rencontrées

| Erreur | Cause | Solution |
|---|---|---|
| `fork/exec ...: operation not permitted` | créer un namespace exige `CAP_SYS_ADMIN` | lancer avec `sudo` |
| `no such file or directory` sur `/bin/bash` après le chroot | chargeur dynamique et bibliothèques absents du rootfs | utiliser le minirootfs Alpine (`/bin/sh`) |
| `ps` n'affiche que l'en-tête | `/proc` du rootfs vide, rien n'y est monté | `mount -t proc proc /proc` |
| `rmdir: Device or resource busy` | des processus sont encore dans le cgroup | quitter tous les shells concernés |
