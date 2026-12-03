# Snapcontrol

Snapcontrol is a little CLI tool to control snapserver. It aims to be a full implementation of the snapcast API.

## Installation
### Download .deb packages (Version 0.6.0)

* [amd64](https://deb.flupps.net/pool/main/s/snapcontrol/snapcontrol_0.6.0_amd64.deb)
* [arm64](https://deb.flupps.net/pool/main/s/snapcontrol/snapcontrol_0.6.0_arm64.deb)
* [armhf](https://deb.flupps.net/pool/main/s/snapcontrol/snapcontrol_0.6.0_armhf.deb)
* [i386](https://deb.flupps.net/pool/main/s/snapcontrol/snapcontrol_0.6.0_i386.deb)

Run `dpkg --print-architecture` to find your architecture.

To install:
`sudo apt install ./snapcontrol_0.6.0_arm64.deb`

### Installation via apt (Ubuntu/Debian/Raspberry Pi OS/etc)

Debian packages for all of the above architectures are available on the repository at deb.flupps.net

```
# set up repository
sudo install -d -m 0755 /etc/apt/keyrings
sudo curl -fsSL https://deb.flupps.net/flupps-archive-keyring.gpg \
    -o /etc/apt/keyrings/flupps-archive-keyring.gpg
echo 'deb [signed-by=/etc/apt/keyrings/flupps-archive-keyring.gpg] https://deb.flupps.net stable main' \
  | sudo tee /etc/apt/sources.list.d/flupps.list

# install the application
sudo apt update
sudo apt install snapcontrol
```

## Usage

```sh
snapcontrol --help
snapcontrol --version
snapcontrol server status
snapcontrol --host 192.168.1.20 --port 1705 server status
```

You can use `export SNAPCONTROL_HOSTNAME=<ip or hostname>` to specify your snapcast server. Defaults to `127.0.0.1`.

`--host` accepts a hostname or IP address and overrides `SNAPCONTROL_HOSTNAME`.

Use `server status --json` to get group, client, and stream IDs in scripts.
The JSON object includes `groups`, `streams`, and `server` details.

```sh
snapcontrol server status --json | jq -r '.groups[].id'
```


### Commands:

| Command                                               | Description                      |
|-------------------------------------------------------|----------------------------------|
| `snapcontrol help`                                    | Show command usage               |
| `snapcontrol version`                                 | Show the snapcontrol CLI version |
| `snapcontrol client status <id\|name>`                | Show status of a specific client |
| `snapcontrol client volume <id\|name> <volume>` 	     | Set volume of a specific client  |
| `snapcontrol client name <id\|name> <name>`	          | Change name of a specific client |
| `snapcontrol client latency <id\|name> <latency>`	    | Set latency of a specific client |
| `snapcontrol group status <id>`                       | Show status of aspecific group   |
| `snapcontrol group mute <id> <true\|false>`           | Mute a specific group            |
| `snapcontrol group stream <id> <streamId>`            | Assign a stream to a group       |
| `snapcontrol group clients <id> <clientId\|name>...`  | Replace a group's clients         |
| `snapcontrol group name <id> <name>`                  | Change name of a specific group  |
| `snapcontrol server status [--json]`                  | Show groups, clients, and streams |
| `snapcontrol server version`                          | 	Show RPC version of server      |
| `snapcontrol server deleteclient <id>`                |                                  |
| `snapcontrol stream add <streamUri>`                  | Add a stream (alias: `addstream`) |
| `snapcontrol stream remove <id>`                      | Remove a stream (alias: `removestream`) |
| `snapcontrol stream control <id> <command> [key=value ...]` | Control a stream           |
| `snapcontrol stream property <id> <property> <jsonValue>` | Set a stream property (alias: `setproperty`) |

### Building snapcontrol
```aiignore
go build
```
