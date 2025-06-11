package unzip

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	yekazip "github.com/yeka/zip"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

// decodeFileName 尝试GB18030解码，失败则返回原始
func decodeFileName(f *yekazip.File) string {
	name := f.Name
	reader := transform.NewReader(strings.NewReader(name), simplifiedchinese.GB18030.NewDecoder())
	decoded, err := io.ReadAll(reader)
	if err == nil && len(decoded) > 0 {
		return string(decoded)
	}
	return name
}

// Unzip 解压zip文件到目标目录，支持中文文件名
func Unzip(src, dest string) error {
	r, err := yekazip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()
	os.MkdirAll(dest, 0755)
	for _, f := range r.File {
		fname := decodeFileName(f)
		fpath := filepath.Join(dest, fname)
		if f.FileInfo().IsDir() {
			os.MkdirAll(fpath, f.Mode())
			continue
		}
		if err := os.MkdirAll(filepath.Dir(fpath), 0755); err != nil {
			return err
		}
		outFile, err := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			outFile.Close()
			return err
		}
		_, err = io.Copy(outFile, rc)
		outFile.Close()
		rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
