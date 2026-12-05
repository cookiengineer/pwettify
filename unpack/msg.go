package unpack

import "bytes"
import "encoding/binary"
import "github.com/richardlehane/mscfb"
import "io"
import "strings"
import "time"

func ExtractMSG(buffer []byte) ([]byte, bool) {

	if IsCFB(buffer) == false {
		return nil, false
	}

	reader, err := mscfb.New(bytes.NewReader(buffer))

	if err != nil {
		return nil, false
	}

	streams := make(map[string][]byte)

	for {

		entry, err := reader.Next()

		if err == io.EOF {
			break
		} else if err != nil {
			return nil, false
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

	return formatMSGStreams(streams)

}

func formatMSGStreams(streams map[string][]byte) ([]byte, bool) {

	subject := msgString(streams, "0037")
	body := msgString(streams, "1000")
	sender := msgString(streams, "0c1a")
	senderEmail := msgString(streams, "0c1f")
	to := msgString(streams, "0e04")
	cc := msgString(streams, "0e03")
	date := msgTime(streams, "0039")

	if date == "" {
		date = msgTime(streams, "0e06")
	}

	if subject == "" && body == "" && sender == "" && senderEmail == "" && to == "" && cc == "" {
		return nil, false
	}

	var result strings.Builder

	if subject != "" {
		result.WriteString("Subject: " + subject + "\n")
	}

	if sender != "" {
		value := sender

		if senderEmail != "" && strings.Contains(sender, senderEmail) == false {
			value += " <" + senderEmail + ">"
		}

		result.WriteString("From: " + value + "\n")
	} else if senderEmail != "" {
		result.WriteString("From: " + senderEmail + "\n")
	}

	if to != "" {
		result.WriteString("To: " + to + "\n")
	}

	if cc != "" {
		result.WriteString("Cc: " + cc + "\n")
	}

	if date != "" {
		result.WriteString("Date: " + date + "\n")
	}

	result.WriteByte('\n')
	result.WriteString(strings.ReplaceAll(body, "\r\n", "\n"))

	output := strings.TrimRight(result.String(), " \t\n")

	if output == "" {
		return nil, false
	}

	return []byte(output + "\n"), true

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
