# P2P

<p align="center">
  <img src=".github/assets/banner.webp" alt="P2P: a panda and three small computers that send files to each other" width="880">
</p>

<p align="center">
  <a href="https://github.com/1995parham-teaching/P2P/actions/workflows/test.yaml"><img src="https://img.shields.io/github/actions/workflow/status/1995parham-teaching/P2P/test.yaml?branch=main&style=flat-square&label=ci" alt="ci"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/1995parham-teaching/P2P?style=flat-square&color=2dd4bf" alt="Go"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache--2.0-f59e0b?style=flat-square" alt="license"></a>
  <a href="https://github.com/1995parham-teaching/P2P"><img src="https://img.shields.io/github/stars/1995parham-teaching/P2P?style=flat-square&color=a855f7" alt="stars"></a>
</p>

Share files between computers with no server in the middle. This is a small peer-to-peer program in Go, written to teach socket programming: the nodes find each other over UDP and send files over TCP.

- 🔎 **Discovery**: each node tells its peers about the peers it knows, so the cluster grows by itself.
- 📦 **Transfer over TCP** from the first peer that answers, with a progress bar.
- 🤝 **A favour for a favour**: a peer that sent you a file gets its answer at once; the others wait 10 seconds.
- 🛟 **Only whole files**: a download that is cut off is removed, never saved as if it were complete.
- 🐳 **A demo with three nodes** in Docker.

## 🚀 Quick start

The demo needs Docker and [just](https://github.com/casey/just).

1. Start three nodes that know each other:

   ```bash
   just demo
   ```

2. Open the first one:

   ```bash
   just attach node1
   ```

3. Press Enter if you don't see the menu. Choose **Download a file** and type `hello-from-node2.txt`. Node 2 answers after 10 seconds, because it doesn't know node 1 yet.
4. Leave the node running with <kbd>Ctrl</kbd>+<kbd>P</kbd>, <kbd>Ctrl</kbd>+<kbd>Q</kbd>, and look at the file:

   ```bash
   cat demo/node1/hello-from-node2.txt
   ```

5. Stop the demo:

   ```bash
   just docker-down
   ```

To run a node without Docker, use `just run`. It asks for the folder to share and for the addresses of the peers. Two nodes on one computer need two ports, for example `P2P_PORT=1379 ./p2p`.

## 🧭 The menu

| Choice | What it does |
| --- | --- |
| List cluster members | shows every peer that the node knows |
| Download a file | asks the cluster for a file by its name, and saves it in the shared folder |
| Ping peers | sends the list of peers now, without waiting for the next round |
| Quit | closes the node |

## 🧩 How it works

```mermaid
sequenceDiagram
    participant A as Node A (wants a file)
    participant B as Node B (has it)
    participant C as Node C (does not)
    rect rgba(45, 212, 191, 0.15)
    Note over A,C: Discovery, over UDP, every 20 seconds
    A->>B: DISCOVER,C
    A->>C: DISCOVER,B
    end
    rect rgba(245, 158, 11, 0.15)
    Note over A,C: Download
    A->>B: Get,resume.pdf (UDP)
    A->>C: Get,resume.pdf (UDP)
    B-->>A: File,1,33680 (UDP)
    A->>B: Get,resume.pdf (TCP, port 33680)
    B-->>A: size, name and content (TCP)
    end
```

A node adds the peers in each `DISCOVER` message to its own list, so it also learns about peers that nobody told it about directly. The first `File` answer wins, and later ones are ignored.

<details>
<summary><b>The protocol, byte by byte</b></summary>

Messages are lines of text with commas between the fields.

| Message | Format | Sent over |
| --- | --- | --- |
| Discover | `DISCOVER,ip1:port1,ip2:port2,...` | UDP |
| Get | `Get,filename` | UDP to ask the cluster, TCP to ask one peer |
| File | `File,1,port` | UDP; `1` means TCP, and `port` is where to fetch the file |

On the TCP connection, the peer answers a `Get` with a header of fixed length and then the file:

| Part | Length | Notes |
| --- | --- | --- |
| Size | 10 bytes | in decimal, filled with `:` |
| Name | 64 bytes | filled with `:`; a longer name is cut, and the client keeps the name it asked for |
| Content | as many bytes as the size says | |

</details>

## ⚙️ Configuration

Put a `config.yml` in the current folder or in `configs/` ([example](configs/config.example.yml)), or use environment variables, which win.

| Key | Variable | Default | Meaning |
| --- | --- | --- | --- |
| `host` | `P2P_HOST` | `127.0.0.1` | the address of this node |
| `port` | `P2P_PORT` | `1378` | the UDP port |
| `period` | `P2P_PERIOD` | `20` | seconds between two discovery rounds |
| `waiting` | `P2P_WAITING` | `100` | seconds to wait for a peer that has the file |
| | `P2P_FOLDER` | | the shared folder |
| | `P2P_CLUSTER` | | the first peers, with commas between them |

With both `P2P_FOLDER` and `P2P_CLUSTER` set, the node asks no questions at the start.

> [!WARNING]
> This is a project to learn from. There is no login and no encryption: anyone who reaches the ports can download every file in the shared folder, its subfolders included. Keep it on a network you trust.

## 🗂️ Where things are

| Folder | What is in it |
| --- | --- |
| `cmd/p2p` | the start of the program and its questions |
| `internal/node` | connects the parts, and the menu |
| `internal/cluster` | the list of peers |
| `internal/message` | the messages, to text and back |
| `internal/udp` | discovery, and who has a file |
| `internal/tcp` | sends and downloads files |
| `internal/config` | the configuration |

## 🛠️ Development

```bash
just build
just test
just lint
```

## 📄 License

[Apache-2.0](LICENSE). The illustration in the banner was made with an image model.
