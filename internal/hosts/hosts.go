package hosts

import (
	"bufio"
	"os"
	"runtime"
	"strings"
)

const marker = "# k8s-deployer"

func getHostsPath() string {
	if runtime.GOOS == "windows" {
		return `C:\Windows\System32\drivers\etc\hosts`
	}
	return "/etc/hosts"
}

func Add(ip, hostname string) error {
	path := getHostsPath()
	
	// Check if already exists
	if exists(hostname) {
		return nil
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.WriteString(ip + " " + hostname + " " + marker + "\n")
	return err
}

func Remove(hostname string) error {
	path := getHostsPath()
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var lines []string
	scanner := bufio.NewScanner(strings.NewReader(string(content)))
	for scanner.Scan() {
		line := scanner.Text()
		// Only remove lines that have BOTH the exact hostname AND our marker
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[1] == hostname && strings.Contains(line, marker) {
			continue // skip this line
		}
		lines = append(lines, line)
	}

	return os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0644)
}

func exists(hostname string) bool {
	content, err := os.ReadFile(getHostsPath())
	if err != nil {
		return false
	}
	
	scanner := bufio.NewScanner(strings.NewReader(string(content)))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 2 && fields[1] == hostname {
			return true
		}
	}
	return false
}
