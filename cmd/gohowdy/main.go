package main

import (
	"fmt"
	"os"
	"os/user"

	"github.com/jalright/gohowdy/internal/cli"
	"github.com/jalright/gohowdy/internal/paths"
)

const version = "3.0.0 BETA"

func main() {
	username := determineUser()

	if len(os.Args) < 2 {
		fmt.Printf("current active user: %s\n\n", username)
		printUsage()
		os.Exit(0)
	}

	args := parseFlags(os.Args[1:], username)

	if os.Geteuid() != 0 && os.Getenv("GOHOWDY_DEV") != "1" {
		fmt.Println("Please run this command as root:\n")
		fmt.Println("\tsudo gohowdy [options] <command>")
		os.Exit(1)
	}

	if !args.plain {
		fmt.Fprintf(os.Stderr, "Config: %s\n", paths.ConfigFilePath())
	}

	if args.user == "root" {
		fmt.Println("Can't run gohowdy commands as root, please run this command with the --user flag")
		os.Exit(1)
	}

	switch args.command {
	case "add":
		label := ""
		if len(args.extraArgs) > 0 {
			label = args.extraArgs[0]
		}
		cli.Add(args.user, label, args.plain, args.y)
	case "list":
		cli.List(args.user, args.plain)
	case "remove":
		if len(args.extraArgs) == 0 {
			fmt.Println("Please add the ID of the model you want to remove as an argument")
			os.Exit(1)
		}
		cli.Remove(args.user, args.extraArgs[0], args.y)
	case "clear":
		cli.Clear(args.user, args.y)
	case "disable":
		if len(args.extraArgs) == 0 {
			fmt.Println("Please add a 0 (enable) or a 1 (disable) as an argument")
			os.Exit(1)
		}
		cli.Disable(args.extraArgs[0])
	case "config":
		cli.Config()
	case "set":
		if len(args.extraArgs) < 2 {
			fmt.Println("Please add a setting you would like to change and the value to set it to")
			os.Exit(1)
		}
		cli.Set(args.extraArgs[0], args.extraArgs[1])
	case "snap":
		cli.Snap()
	case "snapshot":
		cli.Snap()
	case "test":
		cli.Test(args.user)
	case "update":
		cli.Update()
	case "version":
		fmt.Println("GoHowdy " + version)
	default:
		fmt.Printf("Unknown command: %s\n", args.command)
		printUsage()
		os.Exit(1)
	}
}

type parsedArgs struct {
	command   string
	user      string
	y         bool
	plain     bool
	extraArgs []string
}

func parseFlags(args []string, defaultUser string) parsedArgs {
	result := parsedArgs{
		user:  defaultUser,
		y:     false,
		plain: false,
	}

	i := 0
	for i < len(args) {
		arg := args[i]
		if arg == "-U" || arg == "--user" {
			if i+1 < len(args) {
				result.user = args[i+1]
				i += 2
				continue
			}
		} else if arg == "-y" {
			result.y = true
			i++
			continue
		} else if arg == "--plain" {
			result.plain = true
			i++
			continue
		} else if arg == "-h" || arg == "--help" {
			printUsage()
			os.Exit(0)
		} else if !isFlag(arg) {
			result.command = arg
			i++
			break
		}
		i++
	}

	if i < len(args) {
		result.extraArgs = args[i:]
	}

	return result
}

func isFlag(arg string) bool {
	return len(arg) > 0 && arg[0] == '-'
}

func determineUser() string {
	envVars := []string{"SUDO_USER", "DOAS_USER"}
	for _, env := range envVars {
		if u := os.Getenv(env); u != "" {
			return u
		}
	}

	if uid := os.Getenv("PKEXEC_UID"); uid != "" {
		u, err := user.LookupId(uid)
		if err == nil {
			return u.Username
		}
	}

	current, err := user.Current()
	if err == nil {
		return current.Username
	}

	return ""
}

func printUsage() {
	fmt.Printf(`Usage: gohowdy [-U USER] [--plain] [-h] [-y] command [arguments...]

Command line interface for GoHowdy face authentication.

Commands:
  add       Add a face model
  clear     Clear all face models
  config    Open the config file in an editor
  disable   Enable or disable GoHowdy
  list      List known face models
  remove    Remove a specific face model
  set       Set a config option
  snap       Take a snapshot from the camera
  test       Test the camera and face recognition
  update     Extract embedded model to /usr/share/gohowdy/
  version   Show version

Options:
  -U, --user    Set the user account to use
  -y            Skip all questions
  --plain       Print machine-friendly output
  -h, --help    Show this help message
`)
}
