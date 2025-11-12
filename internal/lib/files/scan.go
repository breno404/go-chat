package files

import (
	"io/fs"
	"path/filepath"
)

type FileInfoWithPath struct {
	fs.FileInfo
	Path string
}

func Scan(dir string, channel chan FileInfoWithPath) error {

	defer close(channel)
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		fileInfo, err := d.Info()
		if err != nil {
			return err
		}

		channel <- FileInfoWithPath{FileInfo: fileInfo, Path: path}

		return nil
	})

	return err
}
