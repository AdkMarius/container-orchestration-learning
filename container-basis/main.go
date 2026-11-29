// Realized by watching the video of "Liz Rice - Containers from scratch"
// https://www.youtube.com/watch?v=oSlheqvaRso

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// docker run <image> <cmd> <args>
// go run main.go run <cmd> <args>

func main() {
	switch os.Args[1] {
	case "run":
		run()
	case "child":
		child()
	default:
		panic("bad command")
	}
}

func run() {
	fmt.Printf("Running %v as PID %d\n", os.Args[2:], os.Getpid())
	cmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[2:]...)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	// apply some namespaces
	// unix timesharing system namespace : isolates hostname and domain name
	// process ID namespace : isolates process IDs
	// mount namespace : isolates mount points
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags:   syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS,
		Unshareflags: syscall.CLONE_NEWNS, // unshare the mount namespace to prevent changes from affecting the host
	}

	err := cmd.Run()
	cleanupCg() // supprime le cgroup même si le conteneur s'est terminé en erreur
	must(err)
}

func child() {
	fmt.Printf("Running %v as PID %d\n", os.Args[2:], os.Getpid())

	cg() // set up cgroups to limit the number of processes

	syscall.Sethostname([]byte("marius")) // set hostname for the container

	must(syscall.Chroot("/home/vagrant/containers/ct1")) // change root directory to the container's filesystem
	must(syscall.Chdir("/"))                             // change working directory to the new root
	must(syscall.Mount("proc", "proc", "proc", 0, ""))   // mount the proc filesystem

	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	must(cmd.Run())

	must(syscall.Unmount("proc", 0)) // unmount the proc filesystem after the command has finished
}

const cgroupPath = "/sys/fs/cgroup/mdk"

func cg() {
	// le dossier peut déjà exister (lancement précédent interrompu) : seule cette erreur est tolérée
	if err := os.Mkdir(cgroupPath, 0755); err != nil && !os.IsExist(err) {
		panic(fmt.Errorf("création du cgroup %s : %w", cgroupPath, err))
	}
	if err := os.WriteFile(filepath.Join(cgroupPath, "pids.max"), []byte("20"), 0644); err != nil {
		panic(fmt.Errorf("écriture de pids.max (contrôleur pids activé ?) : %w", err))
	}
	if err := os.WriteFile(filepath.Join(cgroupPath, "cgroup.procs"), fmt.Appendf(nil, "%d", os.Getpid()), 0644); err != nil {
		panic(fmt.Errorf("ajout du processus au cgroup : %w", err))
	}
}

// cleanupCg supprime le cgroup une fois le conteneur terminé.
// Appelé depuis run() (processus parent, hors du cgroup), quand il ne contient plus aucun processus.
func cleanupCg() {
	if err := os.Remove(cgroupPath); err != nil && !os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "attention : impossible de supprimer %s : %v\n", cgroupPath, err)
	}
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
