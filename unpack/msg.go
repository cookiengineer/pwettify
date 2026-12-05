package unpack

import "bytes"
import "encoding/binary"
import "github.com/richardlehane/mscfb"
import "io"
import "strings"
import "time"

type MSGMessage struct {
	Subject     string
	Sender      string
	SenderEmail string
	To          string
	Cc          string
	Date        string
	Body        string
}

func ExtractMSG(buffer []byte) ([]byte, bool) {

	message, ok := ExtractMSGParts(buffer)

	if ok == false {
		return nil, false
	}

	return formatMSGMessage(message), true

}

func ExtractMSGParts(buffer []byte) (MSGMessage, bool) {

	if IsCFB(buffer) == false {
		return MSGMessage{}, false
	}

	reader, err := mscfb.New(bytes.NewReader(buffer))

	if err != nil {
		return MSGMessage{}, false
	}

	streams := make(map[string][]byte)

	for {

		entry, err := reader.Next()

		if err == io.EOF {
			break
		} else if err != nil {
			return MSGMessage{}, false
		}

		if entry.FileInfo().IsDir() || entry.Size <= 0 || entry.Size > MaxDecodedSize {
			continue
		}

		name := strings.ToLower(entry.Name)

		if strings.HasPrefix(name, "__substg1.0_") == false {
			continue
		}

		data, err := readLimited(entry)

		if err != nil {
			continue
		}

		streams[name] = data

	}

	return msgMessageFromStreams(streams)

}

func formatMSGStreams(streams map[string][]byte) ([]byte, bool) {

	message, ok := msgMessageFromStreams(streams)

	if ok == false {
		return nil, false
	}

	return formatMSGMessage(message), true

}

func msgMessageFromStreams(streams map[string][]byte) (MSGMessage, bool) {

	message := MSGMessage{
		Subject:     msgString(streams, "0037"),
		Body:        msgString(streams, "1000"),
		Sender:      msgString(streams, "0c1a"),
		SenderEmail: msgString(streams, "0c1f"),
		To:          msgString(streams, "0e04"),
		Cc:          msgString(streams, "0e03"),
		Date:        msgTime(streams, "0039"),
	}

	if message.Date == "" {
		message.Date = msgTime(streams, "0e06")
	}

	if message.Subject == "" && message.Body == "" && message.Sender == "" && message.SenderEmail == "" && message.To == "" && message.Cc == "" {
		return MSGMessage{}, false
	}

	return message, true

}

func formatMSGMessage(message MSGMessage) []byte {

	var result strings.Builder

	if message.Subject != "" {
		result.WriteString("Subject: " + message.Subject + "\n")
	}

	if message.Sender != "" {
		value := message.Sender

		if message.SenderEmail != "" && strings.Contains(message.Sender, message.SenderEmail) == false {
			value += " <" + message.SenderEmail + ">"
		}

		result.WriteString("From: " + value + "\n")
	} else if message.SenderEmail != "" {
		result.WriteString("From: " + message.SenderEmail + "\n")
	}

	if message.To != "" {
		result.WriteString("To: " + message.To + "\n")
	}

	if message.Cc != "" {
		result.WriteString("Cc: " + message.Cc + "\n")
	}

	if message.Date != "" {
		result.WriteString("Date: " + message.Date + "\n")
	}

	result.WriteByte('\n')
	result.WriteString(strings.ReplaceAll(message.Body, "\r\n", "\n"))

	output := strings.TrimRight(result.String(), " \t\n")

	if output == "" {
		return []byte{}
	}

	return []byte(output + "\n")

}

func msgString(streams map[string][]byte, id string) string {

	unicodeKey := "__substg1.0_" + id + "001f"

	if data, exists := streams[unicodeKey]; exists {
		if value := decodeVBAUnicode(data); value != "" {
			return strings.TrimSpace(value)
		}
	}

	ansiKey := "__substg1.0_" + id + "001e"

	if data, exists := streams[ansiKey]; exists {
		return strings.TrimSpace(decodeVBAString(data, 1252))
	}

	return ""

}

func msgTime(streams map[string][]byte, id string) string {

	key := "__substg1.0_" + id + "0040"
	data, exists := streams[key]

	if exists == false || len(data) < 8 {
		return ""
	}

	filetime := binary.LittleEndian.Uint64(data[0:8])
	seconds := int64(filetime / 10000000)
	nanoseconds := int64(filetime%10000000) * 100

	return time.Unix(seconds-11644473600, nanoseconds).UTC().Format(time.RFC3339)

}
