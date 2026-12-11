package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/adler32"
	"io"
	"os"
)

// mdict-utils 1.3.14 sorts stripped keys but writes "Stripkey".
// Correct the attribute in the staging file before hashing and publishing it.
func normalizeKeyHeader(path string) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	var size uint32
	if err = binary.Read(f, binary.BigEndian, &size); err != nil {
		return err
	}
	if size == 0 || size > 1024*1024 {
		return fmt.Errorf("invalid MDX header size %d", size)
	}
	data := make([]byte, size+4)
	if _, err = io.ReadFull(f, data); err != nil {
		return err
	}
	header := data[:size]
	if adler32.Checksum(header) != binary.LittleEndian.Uint32(data[size:]) {
		return fmt.Errorf("invalid MDX header checksum")
	}
	// The MDict 2.0 XML header is UTF-16LE. Keep its encoded length and all offsets.
	attr := []byte(" \x00S\x00t\x00r\x00i\x00p\x00k\x00e\x00y\x00=\x00")
	if pos := bytes.Index(header, attr); pos >= 0 {
		header[pos+len(" Strip")*2] = 'K'
		binary.LittleEndian.PutUint32(data[size:], adler32.Checksum(header))
		_, err = f.WriteAt(data, 4)
	}
	return err
}
