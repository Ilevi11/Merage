# Protocol: Chat and legacy administration

> Generated from Go source by the local server reference tool.

[Game packets](game-packets.md) · [All opcodes](server-opcodes.md) · [Wire conventions](server-protocol.md) · [Server architecture](server-architecture.md)

Client codecs operate on opcode + body; server packet.Writer emits length + opcode + body. Excerpts preserve the respective construction API. Go wire methods specify widths, not host struct alignment. `Count` is special: see the stack-width compatibility rules. Loops, conditions, helper calls and fixed string sizes are significant; do not flatten them into a single fixed-size struct.

## On this page

| Opcode | Source name |
|---|---|
| [`0x1101`](#opcode-1101) | ChatNormal |
| [`0x1102`](#opcode-1102) | ChatWhisper |
| [`0x1103`](#opcode-1103) | ChatWorld |
| [`0x1104`](#opcode-1104) | ChatGuild |
| [`0x1105`](#opcode-1105) | ChatParty |
| [`0x1106`](#opcode-1106) | ChatError |
| [`0x1107`](#opcode-1107) | ChatShout |
| [`0x1108`](#opcode-1108) | ChatWorldShout |
| [`0x1109`](#opcode-1109) | MobSpeechText |
| [`0x110A`](#opcode-110a) | MobSpeechIndex |
| [`0x1111`](#opcode-1111) | ChatMap |
| [`0x1112`](#opcode-1112) | ChatRaid |
| [`0xF101`](#opcode-f101) | ChatNormalAdmin |
| [`0xF103`](#opcode-f103) | ChatWorldAdmin |
| [`0xF501`](#opcode-f501) | GmCommandError |
| [`0xF702`](#opcode-f702) | GmCommandGetItem |

## Opcode 1101

**`0x1101` — ChatNormal**

Routes normal chat within 30 world units. The server identifies the speaker by character ID and filters delivery by faction and GM visibility.

Declarations: [packet.ChatNormal](../../server/internal/packet/packet.go#L143), [proto.ChatNormal](../../internal/proto/opcodes.go#L127).

**C→S receive adapters:** [handlePublicChat (server/internal/world/chat.go)](../../server/internal/world/chat.go#L77), [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L76)

**S→C serializers:** [buildChatByID (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L152)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1313), [applyChatPacket (internal/game/state_chat_packets.go)](../../internal/game/state_chat_packets.go#L27)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildChatByID — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L152)

**Field operations in source order** — `w.U32(senderID)`.

```go
func buildChatByID(op packet.Opcode, senderID uint32, message string) []byte {
	w := packet.New(op)
	w.U32(senderID)
	writeChatText(w, message)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeChatByID — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L382)

**Field operations in source order** — `r.U32()` → `r.Text()`.

```go
func DecodeChatByID(p []byte) (m Chat, err error) {
	r := NewReader(p)
	m.SenderID, m.Text = r.U32(), r.Text()
	m.Items = readChatItems(r)
	return m, r.Err()
}
```

```go
type Chat struct {
	SenderID  uint32
	Sender    string
	Text      string
	Direction uint8
	Items     ChatItems
}
```

</details>

### Dispatch and client processing

<details><summary>handlePublicChat — server/internal/world/chat.go:77</summary>

[Source branch](../../server/internal/world/chat.go#L77)

```go
case packet.ChatNormal, packet.ChatNormalAdmin:
		// 0x1101: char id + text within 30 units.
		frame, to = buildChatByID(packet.ChatNormal, ch.ID, message), PlayersNear(ch.MapID, ch.PosX, ch.PosZ, chatNormalRadius)
```

</details>

<details><summary>dispatch — server/internal/world/dispatch.go:76</summary>

[Source branch](../../server/internal/world/dispatch.go#L76)

```go
case packet.ChatNormal, packet.ChatWorld, packet.ChatMap, packet.ChatNormalAdmin, packet.ChatWorldAdmin,
		packet.ChatShout, packet.ChatWorldShout:
		s.handleChat(op, p)
```

</details>

<details><summary>Apply — internal/game/state.go:1313</summary>

[Source branch](../../internal/game/state.go#L1313)

```go
case proto.MobSpeechText, proto.MobSpeechIndex, proto.ChatNormal, proto.ChatParty, proto.ChatShout, proto.ChatNormalAdmin, proto.ChatWorld, proto.ChatGuild, proto.ChatMap, proto.ChatRaid, proto.ChatWorldShout, proto.ChatWorldAdmin, proto.ChatWhisper, proto.ChatError:
		return s.applyChatPacket(p, ev)
```

</details>

<details><summary>applyChatPacket — internal/game/state_chat_packets.go:27</summary>

[Source branch](../../internal/game/state_chat_packets.go#L27)

```go
case proto.ChatNormal, proto.ChatParty, proto.ChatShout, proto.ChatNormalAdmin:
		c, err := proto.DecodeChatByID(p)
		if err != nil {
			return ev.packetError(err)
		}
		ev.ChatQuiet = s.receivePlayerChat(ChatLine{Op: op, SenderID: c.SenderID, Text: c.Text, Items: c.Items, Raid: op == proto.ChatParty && s.Party.Raid}, time.Now())
		if !ev.ChatQuiet {
			ev.Text = fmt.Sprintf("chat %d: %s", c.SenderID, s.Chat[len(s.Chat)-1].Text)
		}
```

</details>

## Opcode 1102

**`0x1102` — ChatWhisper**

Sends and delivers a private whisper with the named recipient or sender.

Declarations: [packet.ChatWhisper](../../server/internal/packet/packet.go#L193), [proto.ChatWhisper](../../internal/proto/opcodes.go#L180).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L79)

**S→C serializers:** [buildWhisper (server/internal/world/chat.go)](../../server/internal/world/chat.go#L133)

**Client receive paths:** [audience (internal/game/chat_protection.go)](../../internal/game/chat_protection.go#L110), [Apply (internal/game/state.go)](../../internal/game/state.go#L1313), [applyChatPacket (internal/game/state_chat_packets.go)](../../internal/game/state_chat_packets.go#L46), [recentWhisperRecipients (internal/app/chat.go)](../../internal/app/chat.go#L222), [chatEntry (internal/app/chat.go)](../../internal/app/chat.go#L334)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildWhisper — server/internal/world/chat.go</summary>

[Source definition](../../server/internal/world/chat.go#L133)

**Field operations in source order** — `w.U8(direction)` → `w.FixedString(name, 21)`.

```go
func buildWhisper(direction uint8, name, message string) []byte {
	w := packet.New(packet.ChatWhisper)
	w.U8(direction)
	w.FixedString(name, 21)
	writeChatText(w, message)
	return w.MustFinish()
}
```

</details>

<details><summary>WhisperPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L129)

**Field operations in source order** — `w.Fixed(target, 21, true)` → `w.Text(text)`.

```go
func WhisperPacket(target, text string) []byte {
	if target == "" || text == "" || len(EncodeText(target)) > 20 {
		return nil
	}
	w := NewWriter(ChatWhisper)
	w.Fixed(target, 21, true)
	w.Text(text)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeWhisper — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L396)

**Field operations in source order** — `r.U8()` → `r.Fixed(21)` → `r.Text()`.

```go
func DecodeWhisper(p []byte) (m Chat, err error) {
	r := NewReader(p)
	m.Direction, m.Sender, m.Text = r.U8(), r.Fixed(21), r.Text()
	m.Items = readChatItems(r)
	return m, r.Err()
}
```

```go
type Chat struct {
	SenderID  uint32
	Sender    string
	Text      string
	Direction uint8
	Items     ChatItems
}
```

</details>

<details><summary>handleWhisper — server/internal/world/chat.go</summary>

[Source definition](../../server/internal/world/chat.go#L111)

```go
func (s *Session) handleWhisper(p []byte) {
	if s.char == nil || len(p) < 0x18 || !s.chatLength(p, 0x17) {
		return
	}
	target := fixedText(p, 2, 20)
	msg, err := readChatMessage(append([]byte{0, 0}, p[0x17:]...))
	if err != nil {
		return
	}
	t := FindPlayerByName(target)
	if t == nil || t.CharacterID == s.char.ID || t.Faction() != s.faction || db.SocialBlocked(t.CharacterID, s.char.ID) {
		s.send(buildChatError(1), "0x1106 whisper target not found")
		return
	}
	items, ok := s.chatItemSnapshots(p, 0x17)
	if !ok {
		return
	}
	t.Send(chatWithItems(buildWhisper(0, s.char.Name, msg), items), "0x1102 whisper in")
	s.send(chatWithItems(buildWhisper(1, t.CharacterName, msg), items), "0x1102 whisper out")
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:79</summary>

[Source branch](../../server/internal/world/dispatch.go#L79)

```go
case packet.ChatWhisper:
		s.handleWhisper(p)
```

</details>

<details><summary>audience — internal/game/chat_protection.go:110</summary>

[Source branch](../../internal/game/chat_protection.go#L110)

```go
case proto.ChatWhisper:
		return chatWhisper
```

</details>

<details><summary>Apply — internal/game/state.go:1313</summary>

[Source branch](../../internal/game/state.go#L1313)

```go
case proto.MobSpeechText, proto.MobSpeechIndex, proto.ChatNormal, proto.ChatParty, proto.ChatShout, proto.ChatNormalAdmin, proto.ChatWorld, proto.ChatGuild, proto.ChatMap, proto.ChatRaid, proto.ChatWorldShout, proto.ChatWorldAdmin, proto.ChatWhisper, proto.ChatError:
		return s.applyChatPacket(p, ev)
```

</details>

<details><summary>applyChatPacket — internal/game/state_chat_packets.go:46</summary>

[Source branch](../../internal/game/state_chat_packets.go#L46)

```go
case proto.ChatWhisper:
		c, err := proto.DecodeWhisper(p)
		if err != nil {
			return ev.packetError(err)
		}
		ev.ChatQuiet = s.receivePlayerChat(ChatLine{Op: op, Sender: c.Sender, Text: c.Text, Items: c.Items, Direction: c.Direction}, time.Now())
```

</details>

<details><summary>recentWhisperRecipients — internal/app/chat.go:222</summary>

[Source branch](../../internal/app/chat.go#L222)

```go
if line.Op == proto.ChatWhisper && line.Sender != "" && !line.ChatProtected &&
			!slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(n, line.Sender) }) {
			names = append(names, line.Sender)
		}
```

</details>

<details><summary>chatEntry — internal/app/chat.go:334</summary>

[Source branch](../../internal/app/chat.go#L334)

```go
case proto.ChatWhisper:
			style = 11
			direction := "from"
			if c.Direction == 1 {
				direction = "to"
			}
			body = "Whisper " + direction + " " + name + ": " + c.Text
```

</details>

## Opcode 1103

**`0x1103` — ChatWorld**

Routes trade chat to the speaker's faction and GM recipients, identifying the speaker by name.

Declarations: [packet.ChatWorld](../../server/internal/packet/packet.go#L144), [proto.ChatWorld](../../internal/proto/opcodes.go#L128).

**C→S receive adapters:** [handlePublicChat (server/internal/world/chat.go)](../../server/internal/world/chat.go#L80), [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L76)

**S→C serializers:** [buildChatByName (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L163)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1313), [applyChatPacket (internal/game/state_chat_packets.go)](../../internal/game/state_chat_packets.go#L36), [chatEntry (internal/app/chat.go)](../../internal/app/chat.go#L343)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildChatByName — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L163)

**Field operations in source order** — `w.FixedString(name, 21)`.

```go
func buildChatByName(op packet.Opcode, sender, message string) []byte {
	w := packet.New(op)
	name := sender
	if len(name) > 21 {
		name = textwire.Prefix(name, 21)
	}
	w.FixedString(name, 21)
	writeChatText(w, message)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeChatByName — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L389)

**Field operations in source order** — `r.Fixed(21)` → `r.Text()`.

```go
func DecodeChatByName(p []byte) (m Chat, err error) {
	r := NewReader(p)
	m.Sender, m.Text = r.Fixed(21), r.Text()
	m.Items = readChatItems(r)
	return m, r.Err()
}
```

```go
type Chat struct {
	SenderID  uint32
	Sender    string
	Text      string
	Direction uint8
	Items     ChatItems
}
```

</details>

### Dispatch and client processing

<details><summary>handlePublicChat — server/internal/world/chat.go:80</summary>

[Source branch](../../server/internal/world/chat.go#L80)

```go
case packet.ChatWorld, packet.ChatWorldAdmin:
		// 0x1103 trade: name + text to the whole country (PSendAllCountry).
		frame, to = buildChatByName(packet.ChatWorld, ch.Name, message), AllPlayers()
```

</details>

<details><summary>dispatch — server/internal/world/dispatch.go:76</summary>

[Source branch](../../server/internal/world/dispatch.go#L76)

```go
case packet.ChatNormal, packet.ChatWorld, packet.ChatMap, packet.ChatNormalAdmin, packet.ChatWorldAdmin,
		packet.ChatShout, packet.ChatWorldShout:
		s.handleChat(op, p)
```

</details>

<details><summary>Apply — internal/game/state.go:1313</summary>

[Source branch](../../internal/game/state.go#L1313)

```go
case proto.MobSpeechText, proto.MobSpeechIndex, proto.ChatNormal, proto.ChatParty, proto.ChatShout, proto.ChatNormalAdmin, proto.ChatWorld, proto.ChatGuild, proto.ChatMap, proto.ChatRaid, proto.ChatWorldShout, proto.ChatWorldAdmin, proto.ChatWhisper, proto.ChatError:
		return s.applyChatPacket(p, ev)
```

</details>

<details><summary>applyChatPacket — internal/game/state_chat_packets.go:36</summary>

[Source branch](../../internal/game/state_chat_packets.go#L36)

```go
case proto.ChatWorld, proto.ChatGuild, proto.ChatMap, proto.ChatWorldShout, proto.ChatWorldAdmin:
		c, err := proto.DecodeChatByName(p)
		if err != nil {
			return ev.packetError(err)
		}
		ev.ChatQuiet = s.receivePlayerChat(ChatLine{Op: op, Sender: c.Sender, Text: c.Text, Items: c.Items}, time.Now())
		if !ev.ChatQuiet {
			line := s.Chat[len(s.Chat)-1]
			ev.Text = fmt.Sprintf("chat %s: %s", line.Sender, line.Text)
		}
```

</details>

<details><summary>chatEntry — internal/app/chat.go:343</summary>

[Source branch](../../internal/app/chat.go#L343)

```go
case proto.ChatWorld:
			id, style = 355, 13
```

</details>

## Opcode 1104

**`0x1104` — ChatGuild**

Sends and delivers guild chat.

Declarations: [packet.ChatGuild](../../server/internal/packet/packet.go#L192), [proto.ChatGuild](../../internal/proto/opcodes.go#L179).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L164)

**S→C serializers:** [guildChat (server/internal/world/guild.go)](../../server/internal/world/guild.go#L278)

**Client receive paths:** [audience (internal/game/chat_protection.go)](../../internal/game/chat_protection.go#L108), [Apply (internal/game/state.go)](../../internal/game/state.go#L1313), [applyChatPacket (internal/game/state_chat_packets.go)](../../internal/game/state_chat_packets.go#L36), [chatEntry (internal/app/chat.go)](../../internal/app/chat.go#L341)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>guildChat — server/internal/world/guild.go</summary>

[Source definition](../../server/internal/world/guild.go#L278)

**Field operations in source order** — `w.FixedString(s.char.Name, 21)`.

```go
func (s *Session) guildChat(message string, items proto.ChatItems) {
	guildMu.Lock()
	defer guildMu.Unlock()
	g := s.player.guild.guild
	if g == nil {
		return
	}
	w := packet.New(packet.ChatGuild)
	w.FixedString(s.char.Name, 21)
	writeChatText(w, message)
	g.send(chatWithItems(w.MustFinish(), items), "0x1104 guild chat", nil)
}
```

</details>

<details><summary>DecodeChatByName — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L389)

**Field operations in source order** — `r.Fixed(21)` → `r.Text()`.

```go
func DecodeChatByName(p []byte) (m Chat, err error) {
	r := NewReader(p)
	m.Sender, m.Text = r.Fixed(21), r.Text()
	m.Items = readChatItems(r)
	return m, r.Err()
}
```

```go
type Chat struct {
	SenderID  uint32
	Sender    string
	Text      string
	Direction uint8
	Items     ChatItems
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:164</summary>

[Source branch](../../server/internal/world/dispatch.go#L164)

```go
case packet.ChatGuild:
		if s.char != nil && s.player != nil && len(p) >= 3 && p[2] > 1 && p[2] <= 0x80 {
			if msg, err := readChatMessage(p); err == nil {
				if items, ok := s.chatItemSnapshots(p, 2); ok {
					s.guildChat(msg, items)
				}
			}
		}
```

</details>

<details><summary>audience — internal/game/chat_protection.go:108</summary>

[Source branch](../../internal/game/chat_protection.go#L108)

```go
case proto.ChatGuild:
		return chatGuild
```

</details>

<details><summary>Apply — internal/game/state.go:1313</summary>

[Source branch](../../internal/game/state.go#L1313)

```go
case proto.MobSpeechText, proto.MobSpeechIndex, proto.ChatNormal, proto.ChatParty, proto.ChatShout, proto.ChatNormalAdmin, proto.ChatWorld, proto.ChatGuild, proto.ChatMap, proto.ChatRaid, proto.ChatWorldShout, proto.ChatWorldAdmin, proto.ChatWhisper, proto.ChatError:
		return s.applyChatPacket(p, ev)
```

</details>

<details><summary>applyChatPacket — internal/game/state_chat_packets.go:36</summary>

[Source branch](../../internal/game/state_chat_packets.go#L36)

```go
case proto.ChatWorld, proto.ChatGuild, proto.ChatMap, proto.ChatWorldShout, proto.ChatWorldAdmin:
		c, err := proto.DecodeChatByName(p)
		if err != nil {
			return ev.packetError(err)
		}
		ev.ChatQuiet = s.receivePlayerChat(ChatLine{Op: op, Sender: c.Sender, Text: c.Text, Items: c.Items}, time.Now())
		if !ev.ChatQuiet {
			line := s.Chat[len(s.Chat)-1]
			ev.Text = fmt.Sprintf("chat %s: %s", line.Sender, line.Text)
		}
```

</details>

<details><summary>chatEntry — internal/app/chat.go:341</summary>

[Source branch](../../internal/app/chat.go#L341)

```go
case proto.ChatGuild:
			id, style = 370, 12
```

</details>

## Opcode 1105

**`0x1105` — ChatParty**

Sends and delivers party chat.

Declarations: [packet.ChatParty](../../server/internal/packet/packet.go#L76), [proto.ChatParty](../../internal/proto/opcodes.go#L60).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L150)

**S→C serializers:** [buildChatByID (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L152)

**Client receive paths:** [audience (internal/game/chat_protection.go)](../../internal/game/chat_protection.go#L106), [Apply (internal/game/state.go)](../../internal/game/state.go#L1313), [applyChatPacket (internal/game/state_chat_packets.go)](../../internal/game/state_chat_packets.go#L27), [chatEntry (internal/app/chat.go)](../../internal/app/chat.go#L332)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildChatByID — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L152)

**Field operations in source order** — `w.U32(senderID)`.

```go
func buildChatByID(op packet.Opcode, senderID uint32, message string) []byte {
	w := packet.New(op)
	w.U32(senderID)
	writeChatText(w, message)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeChatByID — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L382)

**Field operations in source order** — `r.U32()` → `r.Text()`.

```go
func DecodeChatByID(p []byte) (m Chat, err error) {
	r := NewReader(p)
	m.SenderID, m.Text = r.U32(), r.Text()
	m.Items = readChatItems(r)
	return m, r.Err()
}
```

```go
type Chat struct {
	SenderID  uint32
	Sender    string
	Text      string
	Direction uint8
	Items     ChatItems
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:150</summary>

[Source branch](../../server/internal/world/dispatch.go#L150)

```go
case packet.ChatParty:
		if s.char != nil {
			if msg, err := readChatMessage(p); err == nil {
				if items, ok := s.chatItemSnapshots(p, 2); ok {
					s.partyChat(msg, items)
				}
			}
		}
```

</details>

<details><summary>audience — internal/game/chat_protection.go:106</summary>

[Source branch](../../internal/game/chat_protection.go#L106)

```go
case proto.ChatParty:
		return chatParty
```

</details>

<details><summary>Apply — internal/game/state.go:1313</summary>

[Source branch](../../internal/game/state.go#L1313)

```go
case proto.MobSpeechText, proto.MobSpeechIndex, proto.ChatNormal, proto.ChatParty, proto.ChatShout, proto.ChatNormalAdmin, proto.ChatWorld, proto.ChatGuild, proto.ChatMap, proto.ChatRaid, proto.ChatWorldShout, proto.ChatWorldAdmin, proto.ChatWhisper, proto.ChatError:
		return s.applyChatPacket(p, ev)
```

</details>

<details><summary>applyChatPacket — internal/game/state_chat_packets.go:27</summary>

[Source branch](../../internal/game/state_chat_packets.go#L27)

```go
case proto.ChatNormal, proto.ChatParty, proto.ChatShout, proto.ChatNormalAdmin:
		c, err := proto.DecodeChatByID(p)
		if err != nil {
			return ev.packetError(err)
		}
		ev.ChatQuiet = s.receivePlayerChat(ChatLine{Op: op, SenderID: c.SenderID, Text: c.Text, Items: c.Items, Raid: op == proto.ChatParty && s.Party.Raid}, time.Now())
		if !ev.ChatQuiet {
			ev.Text = fmt.Sprintf("chat %d: %s", c.SenderID, s.Chat[len(s.Chat)-1].Text)
		}
```

</details>

<details><summary>chatEntry — internal/app/chat.go:332</summary>

[Source branch](../../internal/app/chat.go#L332)

```go
case proto.ChatParty:
			id, style = 353, 10
```

</details>

## Opcode 1106

**`0x1106` — ChatError**

Reports chat delivery or validation failures.

Declarations: [packet.ChatError](../../server/internal/packet/packet.go#L145), [proto.ChatError](../../internal/proto/opcodes.go#L129).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildChatError (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L174)

**Client receive paths:** [SystemPane (internal/game/chat_style.go)](../../internal/game/chat_style.go#L7), [Apply (internal/game/state.go)](../../internal/game/state.go#L1313), [applyChatPacket (internal/game/state_chat_packets.go)](../../internal/game/state_chat_packets.go#L52), [chatEntry (internal/app/chat.go)](../../internal/app/chat.go#L326)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildChatError — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L174)

**Field operations in source order** — `w.U8(result)`.

```go
func buildChatError(result uint8) []byte {
	w := packet.New(packet.ChatError)
	w.U8(result)
	return w.MustFinish()
}
```

</details>

<details><summary>NewReader — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L28)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func NewReader(payload []byte) *Reader {
	r := &Reader{b: payload, off: 2}
	if len(payload) >= 2 {
		r.wide = itemstack.Wide(binary.LittleEndian.Uint16(payload))
	}
	if len(payload) < 2 {
		r.err = ErrShort
	}
	return r
}
```

```go
type Reader struct {
	wide bool
	b    []byte
	off  int
	err  error
}
```

</details>

### Dispatch and client processing

<details><summary>SystemPane — internal/game/chat_style.go:7</summary>

[Source branch](../../internal/game/chat_style.go#L7)

```go
case 0, proto.ChatError:
		return ChatSystemPane(l.Style)
```

</details>

<details><summary>Apply — internal/game/state.go:1313</summary>

[Source branch](../../internal/game/state.go#L1313)

```go
case proto.MobSpeechText, proto.MobSpeechIndex, proto.ChatNormal, proto.ChatParty, proto.ChatShout, proto.ChatNormalAdmin, proto.ChatWorld, proto.ChatGuild, proto.ChatMap, proto.ChatRaid, proto.ChatWorldShout, proto.ChatWorldAdmin, proto.ChatWhisper, proto.ChatError:
		return s.applyChatPacket(p, ev)
```

</details>

<details><summary>applyChatPacket — internal/game/state_chat_packets.go:52</summary>

[Source branch](../../internal/game/state_chat_packets.go#L52)

```go
case proto.ChatError:
		r := proto.NewReader(p)
		code := r.U8()
		if err := r.Err(); err != nil {
			return ev.packetError(err)
		}
		message := fmt.Sprintf("Chat error %d.", code)
		if code == 1 {
			message = "Whisper recipient not found or unavailable."
		}
		id := 0
		if code == 1 {
			id = 347
		}
		s.addChat(ChatLine{Op: op, Text: message, MessageID: id, Style: 1})
```

</details>

<details><summary>chatEntry — internal/app/chat.go:326</summary>

[Source branch](../../internal/app/chat.go#L326)

```go
if c.Op == proto.ChatError && c.MessageID != 0 && messages.Get(c.MessageID) != "" {
		body = messages.Format(c.MessageID, map[string]string{"p": name, "b": c.Text})
	}
```

</details>

## Opcode 1107

**`0x1107` — ChatShout**

Routes shout chat within 100 world units and enforces a per-sender cooldown.

Declarations: [packet.ChatShout](../../server/internal/packet/packet.go#L194), [proto.ChatShout](../../internal/proto/opcodes.go#L181).

**C→S receive adapters:** [handlePublicChat (server/internal/world/chat.go)](../../server/internal/world/chat.go#L83), [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L76)

**S→C serializers:** [buildChatByID (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L152)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1313), [applyChatPacket (internal/game/state_chat_packets.go)](../../internal/game/state_chat_packets.go#L27), [chatEntry (internal/app/chat.go)](../../internal/app/chat.go#L345)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildChatByID — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L152)

**Field operations in source order** — `w.U32(senderID)`.

```go
func buildChatByID(op packet.Opcode, senderID uint32, message string) []byte {
	w := packet.New(op)
	w.U32(senderID)
	writeChatText(w, message)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeChatByID — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L382)

**Field operations in source order** — `r.U32()` → `r.Text()`.

```go
func DecodeChatByID(p []byte) (m Chat, err error) {
	r := NewReader(p)
	m.SenderID, m.Text = r.U32(), r.Text()
	m.Items = readChatItems(r)
	return m, r.Err()
}
```

```go
type Chat struct {
	SenderID  uint32
	Sender    string
	Text      string
	Direction uint8
	Items     ChatItems
}
```

</details>

### Dispatch and client processing

<details><summary>handlePublicChat — server/internal/world/chat.go:83</summary>

[Source branch](../../server/internal/world/chat.go#L83)

```go
case packet.ChatShout:
		// 0x1107: char id + text within 100 units, once every 30 s.
		if time.Now().Before(s.shoutReadyAt) {
			return
		}
		s.shoutReadyAt = time.Now().Add(chatShoutDelay)
		frame, to = buildChatByID(packet.ChatShout, ch.ID, message), PlayersNear(ch.MapID, ch.PosX, ch.PosZ, chatShoutRadius)
```

</details>

<details><summary>dispatch — server/internal/world/dispatch.go:76</summary>

[Source branch](../../server/internal/world/dispatch.go#L76)

```go
case packet.ChatNormal, packet.ChatWorld, packet.ChatMap, packet.ChatNormalAdmin, packet.ChatWorldAdmin,
		packet.ChatShout, packet.ChatWorldShout:
		s.handleChat(op, p)
```

</details>

<details><summary>Apply — internal/game/state.go:1313</summary>

[Source branch](../../internal/game/state.go#L1313)

```go
case proto.MobSpeechText, proto.MobSpeechIndex, proto.ChatNormal, proto.ChatParty, proto.ChatShout, proto.ChatNormalAdmin, proto.ChatWorld, proto.ChatGuild, proto.ChatMap, proto.ChatRaid, proto.ChatWorldShout, proto.ChatWorldAdmin, proto.ChatWhisper, proto.ChatError:
		return s.applyChatPacket(p, ev)
```

</details>

<details><summary>applyChatPacket — internal/game/state_chat_packets.go:27</summary>

[Source branch](../../internal/game/state_chat_packets.go#L27)

```go
case proto.ChatNormal, proto.ChatParty, proto.ChatShout, proto.ChatNormalAdmin:
		c, err := proto.DecodeChatByID(p)
		if err != nil {
			return ev.packetError(err)
		}
		ev.ChatQuiet = s.receivePlayerChat(ChatLine{Op: op, SenderID: c.SenderID, Text: c.Text, Items: c.Items, Raid: op == proto.ChatParty && s.Party.Raid}, time.Now())
		if !ev.ChatQuiet {
			ev.Text = fmt.Sprintf("chat %d: %s", c.SenderID, s.Chat[len(s.Chat)-1].Text)
		}
```

</details>

<details><summary>chatEntry — internal/app/chat.go:345</summary>

[Source branch](../../internal/app/chat.go#L345)

```go
case proto.ChatShout, proto.ChatWorldShout:
			style = 14
```

</details>

## Opcode 1108

**`0x1108` — ChatWorldShout**

The GX client understands the legacy world shout delivery. The world recognizes the request and returns without broadcasting because the item permission that enables it is unavailable.

Declarations: [packet.ChatWorldShout](../../server/internal/packet/packet.go#L195), [proto.ChatWorldShout](../../internal/proto/opcodes.go#L182).

**C→S receive adapters:** [handlePublicChat (server/internal/world/chat.go)](../../server/internal/world/chat.go#L90), [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L76)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1313), [applyChatPacket (internal/game/state_chat_packets.go)](../../internal/game/state_chat_packets.go#L36), [chatEntry (internal/app/chat.go)](../../internal/app/chat.go#L345)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>DecodeChatByName — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L389)

**Field operations in source order** — `r.Fixed(21)` → `r.Text()`.

```go
func DecodeChatByName(p []byte) (m Chat, err error) {
	r := NewReader(p)
	m.Sender, m.Text = r.Fixed(21), r.Text()
	m.Items = readChatItems(r)
	return m, r.Err()
}
```

```go
type Chat struct {
	SenderID  uint32
	Sender    string
	Text      string
	Direction uint8
	Items     ChatItems
}
```

</details>

### Dispatch and client processing

<details><summary>handlePublicChat — server/internal/world/chat.go:90</summary>

[Source branch](../../server/internal/world/chat.go#L90)

```go
case packet.ChatWorldShout:
		// 0x1108 needs the one-shot permission an item grants (CUser
		// +0x5840); no item grants it yet.
		return
```

</details>

<details><summary>dispatch — server/internal/world/dispatch.go:76</summary>

[Source branch](../../server/internal/world/dispatch.go#L76)

```go
case packet.ChatNormal, packet.ChatWorld, packet.ChatMap, packet.ChatNormalAdmin, packet.ChatWorldAdmin,
		packet.ChatShout, packet.ChatWorldShout:
		s.handleChat(op, p)
```

</details>

<details><summary>Apply — internal/game/state.go:1313</summary>

[Source branch](../../internal/game/state.go#L1313)

```go
case proto.MobSpeechText, proto.MobSpeechIndex, proto.ChatNormal, proto.ChatParty, proto.ChatShout, proto.ChatNormalAdmin, proto.ChatWorld, proto.ChatGuild, proto.ChatMap, proto.ChatRaid, proto.ChatWorldShout, proto.ChatWorldAdmin, proto.ChatWhisper, proto.ChatError:
		return s.applyChatPacket(p, ev)
```

</details>

<details><summary>applyChatPacket — internal/game/state_chat_packets.go:36</summary>

[Source branch](../../internal/game/state_chat_packets.go#L36)

```go
case proto.ChatWorld, proto.ChatGuild, proto.ChatMap, proto.ChatWorldShout, proto.ChatWorldAdmin:
		c, err := proto.DecodeChatByName(p)
		if err != nil {
			return ev.packetError(err)
		}
		ev.ChatQuiet = s.receivePlayerChat(ChatLine{Op: op, Sender: c.Sender, Text: c.Text, Items: c.Items}, time.Now())
		if !ev.ChatQuiet {
			line := s.Chat[len(s.Chat)-1]
			ev.Text = fmt.Sprintf("chat %s: %s", line.Sender, line.Text)
		}
```

</details>

<details><summary>chatEntry — internal/app/chat.go:345</summary>

[Source branch](../../internal/app/chat.go#L345)

```go
case proto.ChatShout, proto.ChatWorldShout:
			style = 14
```

</details>

## Opcode 1109

**`0x1109` — MobSpeechText**

Displays monster speech supplied as text by the world.

Declarations: [proto.MobSpeechText](../../internal/proto/mob_speech.go#L6).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildMobAIMessage (server/internal/world/mob_ai_speech.go)](../../server/internal/world/mob_ai_speech.go#L26)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1313), [applyChatPacket (internal/game/state_chat_packets.go)](../../internal/game/state_chat_packets.go#L13), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L88)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMobAIMessage — server/internal/world/mob_ai_speech.go</summary>

[Source definition](../../server/internal/world/mob_ai_speech.go#L26)

**Field operations in source order** — `w.U32(owner)` → `w.U16(index)` → `w.U8(1)` → `w.U32(owner)` → `w.U8(uint8(len(b)))` → `w.Bytes(b)`.

```go
func buildMobAIMessage(owner uint32, index uint16, text string, indexed bool) []byte {
	if indexed {
		w := packet.New(0x110a)
		w.U32(owner)
		w.U16(index)
		return w.MustFinish()
	}
	w := packet.New(0x1109)
	w.U8(1)
	w.U32(owner)
	b := encodeText(text)
	for len(b) > 127 {
		text = string([]rune(text)[:len([]rune(text))-1])
		b = encodeText(text)
	}
	w.U8(uint8(len(b)))
	w.Bytes(b)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeMobSpeech — internal/proto/mob_speech.go</summary>

[Source definition](../../internal/proto/mob_speech.go#L16)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.Text()` → `r.U32()` → `r.U16()`.

```go
func DecodeMobSpeech(p []byte) (MobSpeech, error) {
	r := NewReader(p)
	var speech MobSpeech
	switch Op(p) {
	case MobSpeechText:
		if r.U8() != 1 {
			return speech, fmt.Errorf("invalid mob speech type")
		}
		speech.MobID = r.U32()
		speech.Text = r.Text()
	case MobSpeechIndex:
		speech.MobID = r.U32()
		speech.MessageID = r.U16()
	default:
		return speech, fmt.Errorf("invalid mob speech opcode")
	}
	if e := r.Err(); e != nil {
		return speech, e
	}
	if r.Remaining() != 0 {
		return speech, fmt.Errorf("trailing mob speech bytes")
	}
	return speech, nil
}
```

```go
type MobSpeech struct {
	MobID     uint32
	MessageID uint16
	Text      string
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1313</summary>

[Source branch](../../internal/game/state.go#L1313)

```go
case proto.MobSpeechText, proto.MobSpeechIndex, proto.ChatNormal, proto.ChatParty, proto.ChatShout, proto.ChatNormalAdmin, proto.ChatWorld, proto.ChatGuild, proto.ChatMap, proto.ChatRaid, proto.ChatWorldShout, proto.ChatWorldAdmin, proto.ChatWhisper, proto.ChatError:
		return s.applyChatPacket(p, ev)
```

</details>

<details><summary>applyChatPacket — internal/game/state_chat_packets.go:13</summary>

[Source branch](../../internal/game/state_chat_packets.go#L13)

```go
case proto.MobSpeechText, proto.MobSpeechIndex:
		c, err := proto.DecodeMobSpeech(p)
		if err != nil {
			return ev.packetError(err)
		}
		s.LastMobSpeech = c
		ev.Text = fmt.Sprintf("mob speech %d: %d", c.MobID, c.MessageID)
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:88</summary>

[Source branch](../../internal/app/system_chat.go#L88)

```go
case proto.MobSpeechText:
		if s.LastMobSpeech.Text != "" {
			a.addSystemText(30, 0, s.LastMobSpeech.Text)
		}
```

</details>

## Opcode 110a

**`0x110A` — MobSpeechIndex**

Displays monster speech using a message index that the client resolves.

Declarations: [proto.MobSpeechIndex](../../internal/proto/mob_speech.go#L7).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildMobAIMessage (server/internal/world/mob_ai_speech.go)](../../server/internal/world/mob_ai_speech.go#L26)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1313), [applyChatPacket (internal/game/state_chat_packets.go)](../../internal/game/state_chat_packets.go#L13), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L92)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMobAIMessage — server/internal/world/mob_ai_speech.go</summary>

[Source definition](../../server/internal/world/mob_ai_speech.go#L26)

**Field operations in source order** — `w.U32(owner)` → `w.U16(index)` → `w.U8(1)` → `w.U32(owner)` → `w.U8(uint8(len(b)))` → `w.Bytes(b)`.

```go
func buildMobAIMessage(owner uint32, index uint16, text string, indexed bool) []byte {
	if indexed {
		w := packet.New(0x110a)
		w.U32(owner)
		w.U16(index)
		return w.MustFinish()
	}
	w := packet.New(0x1109)
	w.U8(1)
	w.U32(owner)
	b := encodeText(text)
	for len(b) > 127 {
		text = string([]rune(text)[:len([]rune(text))-1])
		b = encodeText(text)
	}
	w.U8(uint8(len(b)))
	w.Bytes(b)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeMobSpeech — internal/proto/mob_speech.go</summary>

[Source definition](../../internal/proto/mob_speech.go#L16)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.Text()` → `r.U32()` → `r.U16()`.

```go
func DecodeMobSpeech(p []byte) (MobSpeech, error) {
	r := NewReader(p)
	var speech MobSpeech
	switch Op(p) {
	case MobSpeechText:
		if r.U8() != 1 {
			return speech, fmt.Errorf("invalid mob speech type")
		}
		speech.MobID = r.U32()
		speech.Text = r.Text()
	case MobSpeechIndex:
		speech.MobID = r.U32()
		speech.MessageID = r.U16()
	default:
		return speech, fmt.Errorf("invalid mob speech opcode")
	}
	if e := r.Err(); e != nil {
		return speech, e
	}
	if r.Remaining() != 0 {
		return speech, fmt.Errorf("trailing mob speech bytes")
	}
	return speech, nil
}
```

```go
type MobSpeech struct {
	MobID     uint32
	MessageID uint16
	Text      string
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1313</summary>

[Source branch](../../internal/game/state.go#L1313)

```go
case proto.MobSpeechText, proto.MobSpeechIndex, proto.ChatNormal, proto.ChatParty, proto.ChatShout, proto.ChatNormalAdmin, proto.ChatWorld, proto.ChatGuild, proto.ChatMap, proto.ChatRaid, proto.ChatWorldShout, proto.ChatWorldAdmin, proto.ChatWhisper, proto.ChatError:
		return s.applyChatPacket(p, ev)
```

</details>

<details><summary>applyChatPacket — internal/game/state_chat_packets.go:13</summary>

[Source branch](../../internal/game/state_chat_packets.go#L13)

```go
case proto.MobSpeechText, proto.MobSpeechIndex:
		c, err := proto.DecodeMobSpeech(p)
		if err != nil {
			return ev.packetError(err)
		}
		s.LastMobSpeech = c
		ev.Text = fmt.Sprintf("mob speech %d: %d", c.MobID, c.MessageID)
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:92</summary>

[Source branch](../../internal/app/system_chat.go#L92)

```go
case proto.MobSpeechIndex:
		a.systemMessage(30, int(s.LastMobSpeech.MessageID), nil)
```

</details>

## Opcode 1111

**`0x1111` — ChatMap**

Routes area chat to players on the speaker's map, subject to faction filtering. The server identifies the speaker by name.

Declarations: [packet.ChatMap](../../server/internal/packet/packet.go#L146), [proto.ChatMap](../../internal/proto/opcodes.go#L130).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L76)

**S→C serializers:** [buildChatByName (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L163)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1313), [applyChatPacket (internal/game/state_chat_packets.go)](../../internal/game/state_chat_packets.go#L36), [chatEntry (internal/app/chat.go)](../../internal/app/chat.go#L347)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildChatByName — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L163)

**Field operations in source order** — `w.FixedString(name, 21)`.

```go
func buildChatByName(op packet.Opcode, sender, message string) []byte {
	w := packet.New(op)
	name := sender
	if len(name) > 21 {
		name = textwire.Prefix(name, 21)
	}
	w.FixedString(name, 21)
	writeChatText(w, message)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeChatByName — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L389)

**Field operations in source order** — `r.Fixed(21)` → `r.Text()`.

```go
func DecodeChatByName(p []byte) (m Chat, err error) {
	r := NewReader(p)
	m.Sender, m.Text = r.Fixed(21), r.Text()
	m.Items = readChatItems(r)
	return m, r.Err()
}
```

```go
type Chat struct {
	SenderID  uint32
	Sender    string
	Text      string
	Direction uint8
	Items     ChatItems
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:76</summary>

[Source branch](../../server/internal/world/dispatch.go#L76)

```go
case packet.ChatNormal, packet.ChatWorld, packet.ChatMap, packet.ChatNormalAdmin, packet.ChatWorldAdmin,
		packet.ChatShout, packet.ChatWorldShout:
		s.handleChat(op, p)
```

</details>

<details><summary>Apply — internal/game/state.go:1313</summary>

[Source branch](../../internal/game/state.go#L1313)

```go
case proto.MobSpeechText, proto.MobSpeechIndex, proto.ChatNormal, proto.ChatParty, proto.ChatShout, proto.ChatNormalAdmin, proto.ChatWorld, proto.ChatGuild, proto.ChatMap, proto.ChatRaid, proto.ChatWorldShout, proto.ChatWorldAdmin, proto.ChatWhisper, proto.ChatError:
		return s.applyChatPacket(p, ev)
```

</details>

<details><summary>applyChatPacket — internal/game/state_chat_packets.go:36</summary>

[Source branch](../../internal/game/state_chat_packets.go#L36)

```go
case proto.ChatWorld, proto.ChatGuild, proto.ChatMap, proto.ChatWorldShout, proto.ChatWorldAdmin:
		c, err := proto.DecodeChatByName(p)
		if err != nil {
			return ev.packetError(err)
		}
		ev.ChatQuiet = s.receivePlayerChat(ChatLine{Op: op, Sender: c.Sender, Text: c.Text, Items: c.Items}, time.Now())
		if !ev.ChatQuiet {
			line := s.Chat[len(s.Chat)-1]
			ev.Text = fmt.Sprintf("chat %s: %s", line.Sender, line.Text)
		}
```

</details>

<details><summary>chatEntry — internal/app/chat.go:347</summary>

[Source branch](../../internal/app/chat.go#L347)

```go
case proto.ChatMap:
			// Game.exe 0x566d60: SysMsg 482 "[area]<p> : <b>" with style 31, not the shout style.
			id, style = 482, 31
```

</details>

## Opcode 1112

**`0x1112` — ChatRaid**

Sends and delivers raid chat.

Declarations: [packet.ChatRaid](../../server/internal/packet/packet.go#L147), [proto.ChatRaid](../../internal/proto/opcodes.go#L131).

Source notes: raid leader/sub-leader notice, shown as "[Union] <text>"

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L158)

**S→C serializers:** [buildChatByID (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L152)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1313), [applyChatPacket (internal/game/state_chat_packets.go)](../../internal/game/state_chat_packets.go#L20), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L129)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildChatByID — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L152)

**Field operations in source order** — `w.U32(senderID)`.

```go
func buildChatByID(op packet.Opcode, senderID uint32, message string) []byte {
	w := packet.New(op)
	w.U32(senderID)
	writeChatText(w, message)
	return w.MustFinish()
}
```

</details>

<details><summary>ChatPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L109)

**Field operations in source order** — `w.Text(text)`.

```go
func ChatPacket(channel uint8, admin bool, text string) []byte {
	ops := [...]Opcode{ChatNormal, ChatWorld, ChatGuild, ChatParty}
	admins := [...]Opcode{ChatNormalAdmin, ChatWorldAdmin, 0xF104, 0xF105}
	var op Opcode
	switch {
	case channel == ChannelRaid:
		op = ChatRaid
	case channel == ChannelArea:
		op = ChatMap
	case channel == ChannelShout:
		op = ChatShout
	case admin && int(channel) < len(admins):
		op = admins[channel]
	case !admin && int(channel) < len(ops):
		op = ops[channel]
	default:
		return nil
	}
	w := NewWriter(op)
	w.Text(text)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeChatByID — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L382)

**Field operations in source order** — `r.U32()` → `r.Text()`.

```go
func DecodeChatByID(p []byte) (m Chat, err error) {
	r := NewReader(p)
	m.SenderID, m.Text = r.U32(), r.Text()
	m.Items = readChatItems(r)
	return m, r.Err()
}
```

```go
type Chat struct {
	SenderID  uint32
	Sender    string
	Text      string
	Direction uint8
	Items     ChatItems
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:158</summary>

[Source branch](../../server/internal/world/dispatch.go#L158)

```go
case packet.ChatRaid:
		if s.char != nil && s.player != nil {
			if msg, err := readChatMessage(p); err == nil {
				s.raidChat(msg)
			}
		}
```

</details>

<details><summary>Apply — internal/game/state.go:1313</summary>

[Source branch](../../internal/game/state.go#L1313)

```go
case proto.MobSpeechText, proto.MobSpeechIndex, proto.ChatNormal, proto.ChatParty, proto.ChatShout, proto.ChatNormalAdmin, proto.ChatWorld, proto.ChatGuild, proto.ChatMap, proto.ChatRaid, proto.ChatWorldShout, proto.ChatWorldAdmin, proto.ChatWhisper, proto.ChatError:
		return s.applyChatPacket(p, ev)
```

</details>

<details><summary>applyChatPacket — internal/game/state_chat_packets.go:20</summary>

[Source branch](../../internal/game/state_chat_packets.go#L20)

```go
case proto.ChatRaid:
		c, err := proto.DecodeChatByID(p)
		if err != nil {
			return ev.packetError(err)
		}
		s.RaidNotice, s.RaidNoticeSerial = c.Text, s.RaidNoticeSerial+1
		ev.ChatQuiet = true
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:129</summary>

[Source branch](../../internal/app/world_packets.go#L129)

```go
if ev.Op == proto.ChatRaid {
		a.showRaidNotice(a.state.RaidNotice)
		return
	}
```

</details>

## Opcode f101

**`0xF101` — ChatNormalAdmin**

Accepts legacy privileged normal chat only from a GM account. The world forwards it as normal chat under [0x1101](protocol-chat.md#opcode-1101), and the client retains its legacy admin-chat decoder.

Declarations: [packet.ChatNormalAdmin](../../server/internal/packet/packet.go#L216), [proto.ChatNormalAdmin](../../internal/proto/opcodes.go#L203).

**C→S receive adapters:** [handlePublicChat (server/internal/world/chat.go)](../../server/internal/world/chat.go#L77), [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L76)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1313), [applyChatPacket (internal/game/state_chat_packets.go)](../../internal/game/state_chat_packets.go#L27), [chatEntry (internal/app/chat.go)](../../internal/app/chat.go#L350)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>DecodeChatByID — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L382)

**Field operations in source order** — `r.U32()` → `r.Text()`.

```go
func DecodeChatByID(p []byte) (m Chat, err error) {
	r := NewReader(p)
	m.SenderID, m.Text = r.U32(), r.Text()
	m.Items = readChatItems(r)
	return m, r.Err()
}
```

```go
type Chat struct {
	SenderID  uint32
	Sender    string
	Text      string
	Direction uint8
	Items     ChatItems
}
```

</details>

### Dispatch and client processing

<details><summary>handlePublicChat — server/internal/world/chat.go:77</summary>

[Source branch](../../server/internal/world/chat.go#L77)

```go
case packet.ChatNormal, packet.ChatNormalAdmin:
		// 0x1101: char id + text within 30 units.
		frame, to = buildChatByID(packet.ChatNormal, ch.ID, message), PlayersNear(ch.MapID, ch.PosX, ch.PosZ, chatNormalRadius)
```

</details>

<details><summary>dispatch — server/internal/world/dispatch.go:76</summary>

[Source branch](../../server/internal/world/dispatch.go#L76)

```go
case packet.ChatNormal, packet.ChatWorld, packet.ChatMap, packet.ChatNormalAdmin, packet.ChatWorldAdmin,
		packet.ChatShout, packet.ChatWorldShout:
		s.handleChat(op, p)
```

</details>

<details><summary>Apply — internal/game/state.go:1313</summary>

[Source branch](../../internal/game/state.go#L1313)

```go
case proto.MobSpeechText, proto.MobSpeechIndex, proto.ChatNormal, proto.ChatParty, proto.ChatShout, proto.ChatNormalAdmin, proto.ChatWorld, proto.ChatGuild, proto.ChatMap, proto.ChatRaid, proto.ChatWorldShout, proto.ChatWorldAdmin, proto.ChatWhisper, proto.ChatError:
		return s.applyChatPacket(p, ev)
```

</details>

<details><summary>applyChatPacket — internal/game/state_chat_packets.go:27</summary>

[Source branch](../../internal/game/state_chat_packets.go#L27)

```go
case proto.ChatNormal, proto.ChatParty, proto.ChatShout, proto.ChatNormalAdmin:
		c, err := proto.DecodeChatByID(p)
		if err != nil {
			return ev.packetError(err)
		}
		ev.ChatQuiet = s.receivePlayerChat(ChatLine{Op: op, SenderID: c.SenderID, Text: c.Text, Items: c.Items, Raid: op == proto.ChatParty && s.Party.Raid}, time.Now())
		if !ev.ChatQuiet {
			ev.Text = fmt.Sprintf("chat %d: %s", c.SenderID, s.Chat[len(s.Chat)-1].Text)
		}
```

</details>

<details><summary>chatEntry — internal/app/chat.go:350</summary>

[Source branch](../../internal/app/chat.go#L350)

```go
case proto.ChatNormalAdmin:
			style = 16
```

</details>

## Opcode f103

**`0xF103` — ChatWorldAdmin**

Accepts legacy privileged world chat only from a GM account. The world forwards it as trade chat under [0x1103](protocol-chat.md#opcode-1103), and the client retains its legacy admin-chat decoder.

Declarations: [packet.ChatWorldAdmin](../../server/internal/packet/packet.go#L217), [proto.ChatWorldAdmin](../../internal/proto/opcodes.go#L204).

**C→S receive adapters:** [handlePublicChat (server/internal/world/chat.go)](../../server/internal/world/chat.go#L80), [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L76)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1313), [applyChatPacket (internal/game/state_chat_packets.go)](../../internal/game/state_chat_packets.go#L36), [chatEntry (internal/app/chat.go)](../../internal/app/chat.go#L352)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>DecodeChatByName — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L389)

**Field operations in source order** — `r.Fixed(21)` → `r.Text()`.

```go
func DecodeChatByName(p []byte) (m Chat, err error) {
	r := NewReader(p)
	m.Sender, m.Text = r.Fixed(21), r.Text()
	m.Items = readChatItems(r)
	return m, r.Err()
}
```

```go
type Chat struct {
	SenderID  uint32
	Sender    string
	Text      string
	Direction uint8
	Items     ChatItems
}
```

</details>

### Dispatch and client processing

<details><summary>handlePublicChat — server/internal/world/chat.go:80</summary>

[Source branch](../../server/internal/world/chat.go#L80)

```go
case packet.ChatWorld, packet.ChatWorldAdmin:
		// 0x1103 trade: name + text to the whole country (PSendAllCountry).
		frame, to = buildChatByName(packet.ChatWorld, ch.Name, message), AllPlayers()
```

</details>

<details><summary>dispatch — server/internal/world/dispatch.go:76</summary>

[Source branch](../../server/internal/world/dispatch.go#L76)

```go
case packet.ChatNormal, packet.ChatWorld, packet.ChatMap, packet.ChatNormalAdmin, packet.ChatWorldAdmin,
		packet.ChatShout, packet.ChatWorldShout:
		s.handleChat(op, p)
```

</details>

<details><summary>Apply — internal/game/state.go:1313</summary>

[Source branch](../../internal/game/state.go#L1313)

```go
case proto.MobSpeechText, proto.MobSpeechIndex, proto.ChatNormal, proto.ChatParty, proto.ChatShout, proto.ChatNormalAdmin, proto.ChatWorld, proto.ChatGuild, proto.ChatMap, proto.ChatRaid, proto.ChatWorldShout, proto.ChatWorldAdmin, proto.ChatWhisper, proto.ChatError:
		return s.applyChatPacket(p, ev)
```

</details>

<details><summary>applyChatPacket — internal/game/state_chat_packets.go:36</summary>

[Source branch](../../internal/game/state_chat_packets.go#L36)

```go
case proto.ChatWorld, proto.ChatGuild, proto.ChatMap, proto.ChatWorldShout, proto.ChatWorldAdmin:
		c, err := proto.DecodeChatByName(p)
		if err != nil {
			return ev.packetError(err)
		}
		ev.ChatQuiet = s.receivePlayerChat(ChatLine{Op: op, Sender: c.Sender, Text: c.Text, Items: c.Items}, time.Now())
		if !ev.ChatQuiet {
			line := s.Chat[len(s.Chat)-1]
			ev.Text = fmt.Sprintf("chat %s: %s", line.Sender, line.Text)
		}
```

</details>

<details><summary>chatEntry — internal/app/chat.go:352</summary>

[Source branch](../../internal/app/chat.go#L352)

```go
case proto.ChatWorldAdmin:
			id, style = 356, 15
```

</details>

## Opcode f501

**`0xF501` — GmCommandError**

Declares the legacy GM command error opcode.

Declarations: [packet.GmCommandError](../../server/internal/packet/packet.go#L218), [proto.GmCommandError](../../internal/proto/opcodes.go#L205).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

The source inventory contains a declaration without a mapped payload codec or endpoint for this opcode.

## Opcode f702

**`0xF702` — GmCommandGetItem**

Declares the legacy GM get-item command opcode.

Declarations: [packet.GmCommandGetItem](../../server/internal/packet/packet.go#L219), [proto.GmCommandGetItem](../../internal/proto/opcodes.go#L206).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

The source inventory contains a declaration without a mapped payload codec or endpoint for this opcode.
