package runtime

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestNothingInstalledIsSaidPlainly(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "config.json"))

	if !errors.Is(err, ErrNotInstalled) {
		t.Fatalf("got %v, want ErrNotInstalled", err)
	}
}

func TestWhatTheInstallerWroteIsWhatTheAgentReads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	written := Config{Core: Core{
		Runtime: Docker,
		Image:   "ghcr.io/sourceant/sourceant:v1",
		DataDir: "/home/someone/.local/share/sourceant",
	}}

	if err := Save(path, written); err != nil {
		t.Fatalf("saving: %v", err)
	}
	read, err := Load(path)
	if err != nil {
		t.Fatalf("loading: %v", err)
	}

	if read != written {
		t.Errorf("got %+v, want %+v", read, written)
	}
}

func TestARuntimeThatIsNeitherIsRefusedWhenItIsRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, Config{Core: Core{Runtime: "podman"}}); err != nil {
		t.Fatalf("saving: %v", err)
	}

	if _, err := Load(path); err == nil {
		t.Fatal("accepted a runtime that is neither python nor docker")
	}
}

func TestThePythonRuntimeBindsLoopbackDirectly(t *testing.T) {
	core := Core{Runtime: Python, Command: "/opt/sourceant/bin/sourceant"}

	name, args, err := core.Serve(8931)
	if err != nil {
		t.Fatalf("building the command: %v", err)
	}

	if name != "/opt/sourceant/bin/sourceant" {
		t.Errorf("got %q, want the installed command", name)
	}
	want := []string{"serve", "--host", "127.0.0.1", "--port", "8931"}
	if !slices.Equal(args, want) {
		t.Errorf("got %v, want %v", args, want)
	}
}

// A container binding loopback binds its own, which nothing can reach, so it
// has to bind every interface inside and be published to loopback outside.
func TestTheDockerRuntimeBindsInsideAndPublishesOutside(t *testing.T) {
	core := Core{
		Runtime: Docker,
		Image:   "ghcr.io/sourceant/sourceant:v1",
		DataDir: "/data/here",
		Mount:   "/home/someone",
		User:    "501:20",
	}

	name, args, err := core.Serve(8931)
	if err != nil {
		t.Fatalf("building the command: %v", err)
	}

	if name != "docker" {
		t.Errorf("got %q, want docker", name)
	}
	line := strings.Join(args, " ")
	for _, want := range []string{
		"-p 127.0.0.1:8931:8931",
		"--host 0.0.0.0 --port 8931",
		"-v /data/here:/data",
		"-e SOURCEANT_HOME=/data",
		// At the same path on both sides, so one registry of absolute paths
		// means the same thing whichever runtime reads it.
		"-v /home/someone:/home/someone",
		// The image has a home of its own, and nothing the person taught their
		// coding agent is in it.
		"-e SOURCEANT_MACHINE_HOME=/home/someone",
		"--user 501:20",
		"--entrypoint ./sourceant",
		"ghcr.io/sourceant/sourceant:v1 serve",
	} {
		if !strings.Contains(line, want) {
			t.Errorf("%q is missing from: docker %s", want, line)
		}
	}
}

// Every docker flag has to come before the image, or docker reads it as an
// argument to the core instead of to itself.
func TestEveryDockerFlagComesBeforeTheImage(t *testing.T) {
	core := Core{Runtime: Docker, Image: "ghcr.io/sourceant/sourceant:v1", DataDir: "/data/here", User: "501:20"}

	_, args, _ := core.Serve(8931)

	image := slices.Index(args, "ghcr.io/sourceant/sourceant:v1")
	if image == -1 {
		t.Fatal("the image is not in the command")
	}
	for _, flag := range []string{"--rm", "--name", "-p", "-v", "-e", "--user", "--entrypoint"} {
		if at := slices.Index(args, flag); at > image {
			t.Errorf("%s comes after the image, so docker would pass it to the core", flag)
		}
	}
}

func TestADataDirNobodyChoseIsNotMounted(t *testing.T) {
	core := Core{Runtime: Docker, Image: "img"}

	_, args, _ := core.Serve(8931)

	if slices.Contains(args, "-v") {
		t.Errorf("mounted something without being told where: %v", args)
	}
}

func TestDockerLaunchesOnTheSamePortHaveDifferentOwners(t *testing.T) {
	first := Core{Runtime: Docker}
	second := Core{Runtime: Docker}
	_, firstArgs, err := first.Serve(8931)
	if err != nil {
		t.Fatal(err)
	}
	_, secondArgs, err := second.Serve(8931)
	if err != nil {
		t.Fatal(err)
	}
	firstName := firstArgs[slices.Index(firstArgs, "--name")+1]
	secondName := secondArgs[slices.Index(secondArgs, "--name")+1]
	if firstName == secondName || firstName != first.containerName || secondName != second.containerName {
		t.Fatalf("container ownership overlaps: %q and %q", firstName, secondName)
	}
}

func TestAPythonCoreIsToldWhereItsPagesAre(t *testing.T) {
	core := Core{Runtime: Python, Command: "sourceant", UIURL: "http://127.0.0.1:8930"}

	got := core.Environment([]string{"HOME=/home/you"})

	want := []string{
		"HOME=/home/you",
		"LLM_ALLOW_PRIVATE_ENDPOINTS=true",
		"SOURCEANT_UI_URL=http://127.0.0.1:8930",
		"SOURCEANT_AGENT_URL=http://127.0.0.1:8930",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got %q, want %q", got, want)
	}
	if (Core{Runtime: Docker, UIURL: "http://127.0.0.1:8930"}).Environment(nil) != nil {
		t.Error("a container is told through its arguments, not the agent's environment")
	}
}

func TestACoreOnThisMachineMayUseAModelServerOnThisMachine(t *testing.T) {
	core := Core{Runtime: Docker, Image: "core:test"}
	_, args, err := core.Serve(9031)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(args, " "), "-e "+AllowLocalModels) {
		t.Errorf("the container is not allowed a local model server: %q", args)
	}
	if !slices.Contains(Core{Runtime: Python, Command: "sourceant"}.Environment(nil), AllowLocalModels) {
		t.Error("the python core is not allowed a local model server")
	}
}

func TestOnTheHostNetworkTheCoreListensOnLoopbackAndReachesTheAgentThere(t *testing.T) {
	core := Core{Runtime: Docker, Image: "core:test", UIURL: "http://127.0.0.1:8930", HostNetwork: true}

	_, args, err := core.Serve(9031)
	if err != nil {
		t.Fatal(err)
	}
	line := strings.Join(args, " ")
	for _, want := range []string{"--network host", "--host 127.0.0.1", "SOURCEANT_AGENT_URL=http://127.0.0.1:8930"} {
		if !strings.Contains(line, want) {
			t.Errorf("%q is missing from %q", want, line)
		}
	}
	for _, unwanted := range []string{"-p ", "0.0.0.0", "host.docker.internal"} {
		if strings.Contains(line, unwanted) {
			t.Errorf("%q should not be in %q", unwanted, line)
		}
	}
}
