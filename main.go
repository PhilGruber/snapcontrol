package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

func main() {
	success := false
	defer func() {
		if !success {
			os.Exit(1)
		}
	}()

	hostname := os.Getenv("SNAPCONTROL_HOSTNAME")
	if hostname == "" {
		hostname = "127.0.0.1"
	}

	flags := flag.NewFlagSet("snapcontrol", flag.ContinueOnError)
	host := flags.String("host", hostname, "Snapserver hostname or IP")
	port := flags.Int("port", 1705, "Snapserver TCP control port")
	showHelp := flags.Bool("help", false, "show command usage")
	showVersion := flags.Bool("version", false, "show the snapcontrol CLI version")
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), usage)
		fmt.Fprintln(flags.Output(), "Use 'snapcontrol --help' for more information")
	}
	if err := flags.Parse(os.Args[1:]); err != nil {
		return
	}

	args := flags.Args()
	if *showHelp || (len(args) > 0 && args[0] == "help") {
		printHelp()
		success = true
		return
	}
	if *showVersion || (len(args) > 0 && strings.EqualFold(args[0], "version")) {
		fmt.Println("snapcontrol version " + AppVersion)
		success = true
		return
	}
	if len(args) == 0 {
		fmt.Println(usage)
		fmt.Println("Use 'snapcontrol --help' for more information")
		return
	}
	if strings.TrimSpace(*host) == "" {
		fmt.Fprintln(os.Stderr, "--host must be a hostname or IP address")
		return
	}
	if *port < 1 || *port > 65535 {
		fmt.Fprintln(os.Stderr, "--port must be between 1 and 65535")
		return
	}

	subsystem := strings.ToLower(args[0])
	client := newRpcClient(*host, *port, false)

	switch subsystem {
	case "client":
		if len(args) < 3 {
			fmt.Println("Usage: snapcontrol client <status|volume|name|latency> <clientId> [<value>]")
			return
		}
		command := strings.ToLower(args[1])
		clientId := args[2]
		switch command {
		case "status":
			cl, err := client.ClientGetStatus(clientId)
			if err != nil {
				printOrError("", err)
				return
			}
			fmt.Printf("Client %s: %s. Volume: %d%%\n", cl.Id, cl.Config.Name, cl.Config.Volume.Percent)
		case "volume":
			if len(args) < 4 {
				fmt.Println("Usage: snapcontrol client volume <clientId> <volume>")
				return
			}
			volumeStr := args[3]
			if volumeStr == "" {
				fmt.Println("Invalid volume value: empty value")
				return
			}
			relative := volumeStr[0] == '+' || volumeStr[0] == '-'
			volume, err := strconv.Atoi(volumeStr)
			if err != nil {
				fmt.Println("Invalid volume value:", err)
				return
			}
			if !relative && (volume < 0 || volume > 100) {
				fmt.Println("Volume must be between 0 and 100")
				return
			}
			if relative {
				cl, err := client.ClientGetStatus(clientId)
				if err != nil {
					fmt.Println("Error getting client status:", err)
					return
				}
				volume += cl.Config.Volume.Percent
				if volume < 0 {
					volume = 0
				} else if volume > 100 {
					volume = 100
				}
			}
			err = client.ClientSetVolume(clientId, volume)
			if !printOrError(fmt.Sprintf("Volume set to %d%%", volume), err) {
				return
			}
		case "name":
			if len(args) < 4 {
				fmt.Println("Usage: snapcontrol client name <clientId> <name>")
				return
			}
			name := args[3]
			err := client.ClientSetName(clientId, name)
			if !printOrError(fmt.Sprintf("Name set to %s\n", name), err) {
				return
			}
		case "latency":
			if len(args) < 4 {
				fmt.Println("Usage: snapcontrol client latency <clientId> <latency>")
				return
			}
			latency, err := strconv.Atoi(args[3])
			if err != nil {
				fmt.Println("Invalid latency value:", err)
				return
			}
			err = client.SetClientLatency(clientId, latency)
			if !printOrError(fmt.Sprintf("Latency set to %d\n", latency), err) {
				return
			}
		default:
			fmt.Println("Usage: snapcontrol client <status|volume|name|latency> <clientId> [<value>]")
			return
		}
	case "group":
		if len(args) < 3 {
			fmt.Println("Usage: snapcontrol group <status|mute|stream|clients|name> <groupId>")
			return
		}
		command := strings.ToLower(args[1])
		groupId := args[2]
		switch command {
		case "status":
			group, err := client.GroupGetStatus(groupId)
			if err != nil {
				printOrError("", err)
				return
			}
			fmt.Printf("\t%-36s %-16s %-16s %-9s %-12s\n", "Id", "Name", "Host", "Volume", "Latency")
			for _, client := range group.Clients {
				fmt.Printf("\t%-36s %-16s %-16s %5d%% %8dms\n", client.Id, client.Config.Name, client.Host.Name, client.Config.Volume.Percent, client.Config.Latency)
			}
		case "mute":
			if len(args) < 4 {
				fmt.Println("Usage: snapcontrol group mute <groupId> <true|false>")
				return
			}
			mute, err := strconv.ParseBool(args[3])
			if err != nil {
				fmt.Println("Mute must be true or false")
				return
			}
			err = client.SetGroupMute(groupId, mute)
			if !printOrError("Mute set", err) {
				return
			}
		case "clients":
			if len(args) < 4 {
				fmt.Println("Usage: snapcontrol group clients <groupId> <clientId|name>...")
				return
			}
			_, err := client.SetGroupClients(groupId, args[3:])
			if !printOrError("Group clients set", err) {
				return
			}
		case "stream":
			if len(args) < 4 {
				fmt.Println("Usage: snapcontrol group stream <groupId> <streamId>")
				return
			}
			err := client.SetGroupStream(groupId, args[3])
			if !printOrError("Group stream set", err) {
				return
			}
		case "name":
			if len(args) < 4 {
				fmt.Println("Usage: snapcontrol group name <groupId> <name>")
				return
			}
			err := client.SetGroupName(groupId, args[3])
			if !printOrError("Name set", err) {
				return
			}
		default:
			fmt.Println("Usage: snapcontrol group <status|mute|stream|clients|name> <groupId>")
			return
		}
	case "server":
		if len(args) < 2 {
			fmt.Println("Usage: snapcontrol server <status|version|deleteclient> [args]")
			return
		}
		command := strings.ToLower(args[1])
		switch command {
		case "status":
			svr, err := client.ServerGetStatus()
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
			if len(args) > 2 && args[2] == "--json" {
				if err := json.NewEncoder(os.Stdout).Encode(svr); err != nil {
					fmt.Fprintln(os.Stderr, err)
					return
				}
				break
			}
			for _, group := range svr.Groups {
				if group.Name == "" {
					fmt.Printf("Group: %s\n", group.Id)
				} else {
					fmt.Printf("Group: %s (ID: %s)\n", group.Name, group.Id)
				}
				for _, client := range group.Clients {
					fmt.Printf("\tClient %-36s %-16s %-16s %5d%% %8dms\n", client.Id, client.Config.Name, client.Host.Name, client.Config.Volume.Percent, client.Config.Latency)
				}
				fmt.Println()
			}
			for _, stream := range svr.Streams {
				fmt.Printf("Stream %s: %s (%s)\n", stream.Id, stream.Status, stream.Uri.Scheme)
			}
		case "version":
			version, err := client.ServerGetRPCVersion()
			if err != nil {
				printOrError("", err)
				return
			}
			fmt.Println("Server version: ", version)
		case "deleteclient":
			if len(args) < 3 {
				fmt.Println("Usage: snapcontrol server deleteclient <clientId>")
				return
			}
			err := client.ServerDeleteClient(args[2])
			if !printOrError("Client deleted", err) {
				return
			}
		default:
			fmt.Println("Usage: snapcontrol server <status|version|deleteclient> [args]")
			return
		}
	case "stream":
		if len(args) < 2 {
			fmt.Println("Usage: snapcontrol stream <add|remove|control|property> [args]")
			return
		}
		command := strings.ToLower(args[1])
		switch command {
		case "add", "addstream":
			if len(args) < 3 {
				fmt.Println("Usage: snapcontrol stream add <streamUri>")
				return
			}
			streamURI, err := url.Parse(args[2])
			if err != nil || streamURI.Scheme == "" {
				fmt.Println("Invalid stream URI: a URI with a scheme is required")
				return
			}
			id, err := client.StreamAdd(args[2])
			if !printOrError(fmt.Sprintf("Stream added: %s", id), err) {
				return
			}
		case "remove", "removestream":
			if len(args) < 3 {
				fmt.Println("Usage: snapcontrol stream remove <streamId>")
				return
			}
			id, err := client.StreamRemove(args[2])
			if !printOrError(fmt.Sprintf("Stream removed: %s", id), err) {
				return
			}
		case "control":
			if len(args) < 4 {
				fmt.Println("Usage: snapcontrol stream control <streamId> <command> [key=value ...]")
				return
			}
			params, err := parseParameters(args[4:])
			if err != nil {
				fmt.Println("Invalid control parameter:", err)
				return
			}
			err = client.StreamControl(args[2], args[3], params)
			if !printOrError("Stream command sent", err) {
				return
			}
		case "property", "setproperty":
			if len(args) < 5 {
				fmt.Println("Usage: snapcontrol stream property <streamId> <property> <jsonValue>")
				return
			}
			value, err := parseRequiredJSONValue(args[4])
			if err != nil {
				fmt.Println("Invalid property value:", err)
				return
			}
			err = client.StreamSetProperty(args[2], args[3], value)
			if !printOrError("Stream property set", err) {
				return
			}
		default:
			fmt.Println("Usage: snapcontrol stream <add|remove|control|property> [args]")
			return
		}
	default:
		fmt.Println(usage)
		fmt.Println("Use 'snapcontrol --help' for more information")
		return
	}
	success = true
}

func parseParameters(args []string) (map[string]any, error) {
	params := make(map[string]any, len(args))
	for _, arg := range args {
		key, value, found := strings.Cut(arg, "=")
		if !found || key == "" {
			return nil, fmt.Errorf("%q must use key=value form", arg)
		}
		params[key] = parseJSONValue(value)
	}
	return params, nil
}

func parseJSONValue(value string) any {
	var parsed any
	if json.Unmarshal([]byte(value), &parsed) == nil {
		return parsed
	}
	return value
}

func parseRequiredJSONValue(value string) (any, error) {
	var parsed any
	if err := json.Unmarshal([]byte(value), &parsed); err != nil {
		return nil, fmt.Errorf("must be valid JSON (quote string values): %w", err)
	}
	return parsed, nil
}

func printOrError(msg string, err error) bool {
	if err != nil {
		fmt.Println(err)
		return false
	} else {
		fmt.Println(msg)
		return true
	}
}

const usage = "Usage: snapcontrol [options] <client|group|server|stream> <command> [args]"

func printHelp() {
	fmt.Println(usage)
	fmt.Println()
	fmt.Println("Options (before the command):")
	fmt.Println("  --help          Show command usage")
	fmt.Println("  --version       Show the snapcontrol CLI version")
	fmt.Println("  --host HOST     Snapserver hostname or IP (defaults to SNAPCONTROL_HOSTNAME or 127.0.0.1)")
	fmt.Println("  --port PORT     Snapserver TCP control port (default 1705)")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("client status <id>")
	fmt.Println("\tShow status of a specific client")
	fmt.Println()
	fmt.Println("client volume <id> <volume>")
	fmt.Println("\tSet volume of a specific client")
	fmt.Println()
	fmt.Println("client name <id> <name>")
	fmt.Println("\tChange name of a specific client")
	fmt.Println()
	fmt.Println("client latency <id> <latency>")
	fmt.Println("\tSet latency of a specific client")
	fmt.Println()
	fmt.Println("group status <id>")
	fmt.Println("group mute <id> <true|false>")
	fmt.Println("group stream <id> <streamId>")
	fmt.Println("\tAssign a stream to a group")
	fmt.Println("group clients <id> <clientId|name>...")
	fmt.Println("\tReplace the clients assigned to a group")
	fmt.Println("group name <id> <name>")
	fmt.Println()
	fmt.Println("server status [--json]")
	fmt.Println("\tShow groups, clients, and streams. Use --json for machine-readable output.")
	fmt.Println("server version")
	fmt.Println("\tShow RPC version of server")
	fmt.Println("server deleteclient <id>")
	fmt.Println()
	fmt.Println("stream add <streamUri>")
	fmt.Println("stream remove <streamId>")
	fmt.Println("stream control <streamId> <command> [key=value ...]")
	fmt.Println("stream property <streamId> <property> <jsonValue>")
}
