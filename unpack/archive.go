package unpack

import "archive/tar"
import archivezip "archive/zip"
import "bytes"
import "github.com/bodgit/sevenzip"
import "github.com/nwaples/rardecode/v2"
import yekazip "github.com/yeka/zip"
import "io"
import "io/fs"

func detectZip(buffer []byte) bool {
	return len(buffer) >= 4 && bytes.HasPrefix(buffer, []byte("PK\x03\x04"))
}

func walkZip(buffer []byte, callback func(Entry) error) error {

	reader, err := archivezip.NewReader(bytes.NewReader(buffer), int64(len(buffer)))

	if err != nil {
		return walkZipEncrypted(buffer, callback)
	}

	for _, file := range reader.File {
		if file.Flags&0x1 != 0 {
			return walkZipEncrypted(buffer, callback)
		}
	}

	count := 0

	for _, file := range reader.File {

		if file.FileInfo().IsDir() {
			continue
		}

		if count >= MaxEntries {
			return ErrTooManyEntries
		}

		count++

		reader, err := file.Open()

		if err != nil {
			return err
		}

		data, err := readLimited(reader)
		reader.Close()

		if err != nil {
			return err
		}

		if err := callback(Entry{cleanName(file.Name), data}); err != nil {
			return err
		}

	}

	return nil

}

func walkZipEncrypted(buffer []byte, callback func(Entry) error) error {

	reader, err := yekazip.NewReader(bytes.NewReader(buffer), int64(len(buffer)))

	if err != nil {
		return err
	}

	count := 0

	for _, file := range reader.File {

		if file.FileInfo().IsDir() {
			continue
		}

		if count >= MaxEntries {
			return ErrTooManyEntries
		}

		count++

		data, err := readZipFile(file)

		if err != nil {
			return err
		}

		if err := callback(Entry{cleanName(file.Name), data}); err != nil {
			return err
		}

	}

	return nil

}

func readZipFile(file *yekazip.File) ([]byte, error) {

	var lastError error

	for _, password := range passwords {

		file.SetPassword(password)

		reader, err := file.Open()

		if err != nil {
			lastError = err
			continue
		}

		data, err := readLimited(reader)
		reader.Close()

		if err == nil {
			return data, nil
		}

		lastError = err

	}

	return nil, lastError

}

func detectTar(buffer []byte) bool {
	return len(buffer) >= 512 && bytes.Equal(buffer[257:262], []byte("ustar"))
}

func walkTar(buffer []byte, callback func(Entry) error) error {

	reader := tar.NewReader(bytes.NewReader(buffer))
	count := 0

	for {

		header, err := reader.Next()

		if err == io.EOF {
			break
		} else if err != nil {
			return err
		}

		if header.FileInfo().IsDir() {
			continue
		}

		if header.Typeflag != tar.TypeReg && header.Typeflag != tar.TypeRegA {
			continue
		}

		if count >= MaxEntries {
			return ErrTooManyEntries
		}

		count++

		data, err := readLimited(reader)

		if err != nil {
			return err
		}

		if err := callback(Entry{cleanName(header.Name), data}); err != nil {
			return err
		}

	}

	return nil

}

func detectSevenZip(buffer []byte) bool {
	return len(buffer) >= 6 && bytes.HasPrefix(buffer, []byte{'7', 'z', 0xbc, 0xaf, 0x27, 0x1c})
}

func walkSevenZip(buffer []byte, callback func(Entry) error) error {

	var lastError error

	for _, password := range passwords {

		reader, err := sevenzip.NewReaderWithPassword(bytes.NewReader(buffer), int64(len(buffer)), password)

		if err != nil {
			lastError = err
			continue
		}

		var callbackError error

		err = walkSevenZipReader(reader, func(entry Entry) error {
			if err := callback(entry); err != nil {
				callbackError = err
				return err
			}
			return nil
		})

		if callbackError != nil {
			return callbackError
		}

		if err == nil {
			return nil
		}

		lastError = err

	}

	return lastError

}

func walkSevenZipReader(reader *sevenzip.Reader, callback func(Entry) error) error {

	count := 0

	return fs.WalkDir(reader, ".", func(path string, entry fs.DirEntry, err error) error {

		if err != nil {
			return err
		}

		if entry.IsDir() || entry.Type().IsRegular() == false {
			return nil
		}

		if count >= MaxEntries {
			return ErrTooManyEntries
		}

		count++

		file, err := reader.Open(path)

		if err != nil {
			return err
		}

		data, err := readLimited(file)
		file.Close()

		if err != nil {
			return err
		}

		return callback(Entry{cleanName(path), data})

	})

}

func detectRAR(buffer []byte) bool {
	return len(buffer) >= 7 && (bytes.HasPrefix(buffer, []byte("Rar!\x1a\x07\x00")) || bytes.HasPrefix(buffer, []byte("Rar!\x1a\x07\x01\x00")))
}

func walkRAR(buffer []byte, callback func(Entry) error) error {

	var lastError error

	for _, password := range passwords {

		var reader *rardecode.Reader
		var err error

		if password == "" {
			reader, err = rardecode.NewReader(bytes.NewReader(buffer))
		} else {
			reader, err = rardecode.NewReader(bytes.NewReader(buffer), rardecode.Password(password))
		}

		if err != nil {
			lastError = err
			continue
		}

		var callbackError error

		err = walkRARReader(reader, func(entry Entry) error {
			if err := callback(entry); err != nil {
				callbackError = err
				return err
			}
			return nil
		})

		if callbackError != nil {
			return callbackError
		}

		if err == nil {
			return nil
		}

		lastError = err

	}

	return lastError

}

func walkRARReader(reader *rardecode.Reader, callback func(Entry) error) error {

	count := 0

	for {

		header, err := reader.Next()

		if err == io.EOF {
			break
		} else if err != nil {
			return err
		}

		if header.IsDir {
			continue
		}

		if count >= MaxEntries {
			return ErrTooManyEntries
		}

		count++

		data, err := readLimited(reader)

		if err != nil {
			return err
		}

		if err := callback(Entry{cleanName(header.Name), data}); err != nil {
			return err
		}

	}

	return nil

}
