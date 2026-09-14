# VoidDrop

Cliente CLI peer-to-peer para transferência de arquivos grandes via **WebRTC**, com sinalização por WebSocket e travessia de NAT (STUN / UDP hole punching).

O arquivo nunca é carregado inteiro em memória: o desenho do projeto é **stream por chunks**, inclusive para retomada de sessão.

> **Estado atual:** o cliente Go cria/entra em salas e completa o handshake WebRTC (SDP + ICE). A transferência pelo DataChannel e o servidor de sinalização C# ainda estão no roadmap.

---

## Como funciona

Dois peers se encontram através de um servidor de sinalização. Depois disso, o tráfego de arquivo vai **máquina a máquina**.

```mermaid
sequenceDiagram
    participant S as Sender (CLI)
    participant Sig as Sinalização (WebSocket)
    participant R as Receiver (CLI)

    S->>Sig: action create
    Sig-->>S: sala (código)
    R->>Sig: action join + código
    Sig-->>S: peer entrou
    S->>Sig: offer (SDP)
    Sig-->>R: offer
    R->>Sig: answer (SDP)
    Sig-->>S: answer
    S->>Sig: ICE candidates
    R->>Sig: ICE candidates
    Note over S,R: Conexão P2P WebRTC estabelecida
```

```
┌─────────────┐   WebSocket    ┌──────────────────┐   WebSocket    ┌──────────────┐
│  voiddrop   │ ◄────────────► │  Sinalização     │ ◄────────────► │  voiddrop    │
│  send       │                │  (rooms / SDP)   │                │  recive      │
└──────┬──────┘                └──────────────────┘                └──────┬───────┘
       │                                                                  │
       │                    WebRTC (P2P / DataChannel)                    │
       └──────────────────────────────────────────────────────────────────┘
```

O servidor **não** armazena o arquivo. Ele só troca mensagens de sinalização (criar sala, join, offer, answer, ICE).

---

## O que já existe

| Peça | Status |
|------|--------|
| CLI Cobra (`send` / `recive`) | Implementado |
| UI no terminal (logo, spinners) | Implementado |
| Cliente WebSocket + rooms | Implementado |
| PeerConnection WebRTC (Pion) + STUN | Implementado |
| Troca de SDP (offer/answer) e ICE | Implementado |
| Transferência por DataChannel | Planejado |
| Streaming em chunks / retomada | Planejado |
| Servidor de sinalização C# | Planejado |

---

## Requisitos

- [Go](https://go.dev/dl/) **1.25+**
- Servidor de sinalização em `ws://127.0.0.1:8080/VoidDrop` (ainda não faz parte deste repositório)
- Rede com UDP liberado quando possível; STUN público: `stun:stun.l.google.com:19302`

---

## Build

```bash
git clone https://github.com/OImmortal/VoidDrop.git
cd VoidDrop/VoidDrop_V1
go build -o voiddrop .
```

No Windows, o binário gerado é `voiddrop.exe`.

Ajuda da CLI:

```bash
./voiddrop --help
./voiddrop send --help
./voiddrop recive --help
```

---

## Uso

Dois terminais, com o servidor de sinalização no ar.

**Quem envia** — cria a sala e imprime o código:

```bash
./voiddrop send
```

**Quem recebe** — entra com o código da sala:

```bash
./voiddrop recive -r <codigo>
```

A flag `--file` / `-f` no `send` já existe, mas **ainda não envia o arquivo**. Hoje o fluxo para na conexão P2P.

O processo fica aberto até Enter (o handshake e os candidatos ICE continuam em background).

---

## Protocolo de sinalização

Mensagens JSON no WebSocket. `action` é um inteiro:

| Valor | Nome | Papel |
|------:|------|--------|
| 0 | Create | Sender pede uma sala |
| 1 | Join | Receiver entra; servidor avisa os dois |
| 2 | Offer | SDP do sender |
| 3 | Answer | SDP do receiver |
| 4 | IceCandidate | Candidato ICE |
| 5 | Close | Encerramento |

Formato atual no cliente:

```json
{
  "action": 0,
  "room": "",
  "payload": { "type": "", "sdp": "" },
  "icecandidate": {}
}
```

- Endpoint padrão: `ws://127.0.0.1:8080/VoidDrop`
- `payload` carrega `SessionDescription` (offer/answer)
- `icecandidate` carrega `ICECandidateInit`

---

## Estrutura do repositório

```
VoidDrop/
├── README.md
├── VoidDrop_V1/                 # cliente Go
│   ├── main.go
│   ├── cmd/
│   │   ├── root.go              # CLI raiz
│   │   ├── send.go              # cria sala (sender)
│   │   └── recive.go            # entra na sala (receiver)
│   ├── Service/
│   │   └── websocket_service.go # WebSocket + WebRTC
│   ├── Models/
│   │   └── RequestModel.go      # contrato JSON
│   └── View/
│       └── view.go              # logo e feedback no terminal
└── .cursor/                     # skills e convenção de tasks
```

Dependências principais: [Cobra](https://github.com/spf13/cobra), [gorilla/websocket](https://github.com/gorilla/websocket), [Pion WebRTC](https://github.com/pion/webrtc), [lipgloss](https://github.com/charmbracelet/lipgloss).

---

## Roadmap

1. **Servidor C# de sinalização** — rooms, broker WebSocket, limite anti-DoS (~16 KB por mensagem).
2. **DataChannel** — envio/recebimento em chunks, sem `ReadFile` do arquivo inteiro.
3. **Retomada** — continuar transferência após queda de sessão.
4. **Payload adiado** — `json.RawMessage` / `JsonElement` para SDP e ICE conforme a fase.

Regra de engenharia: **zero carga do arquivo em RAM**. Sempre stream/chunks.

---

## Desenvolvimento

```bash
cd VoidDrop_V1
go run . send
go run . recive -r <codigo>
```

Planejamento interno do projeto (PO → DEV → QA) vive em `.cursor/tasks/`.

---

## Licença

O arquivo `VoidDrop_V1/LICENSE` ainda está vazio. A licença será definida em breve.
