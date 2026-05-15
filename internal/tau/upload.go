package tau

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"sagu.hiragi.com/configs"
)

var contador = 0

type UploadedFile struct {
	Filename     string
	OriginalName string
	Size         int
}

func Upload(r *http.Request, field string, replace string) (UploadedFile, error) {
	res := UploadedFile{
		Filename:     "",
		OriginalName: "",
		Size:         0,
	}

	file, handler, err := r.FormFile(field)
	if err != nil {
		return res, err
	}
	defer file.Close()

	upload_path := configs.GetUploadPath()

	ano := time.Now().Year()
	folder := fmt.Sprintf("%d/%02d/", ano, contador)
	contador++

	filename := folder + RandString(32) + filepath.Ext(handler.Filename)

	tempFile, err := os.Create(upload_path + "/" + filename)
	if err != nil {
		return res, err
	}
	defer tempFile.Close()

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return res, err
	}

	fileSize, err := tempFile.Write(fileBytes)
	if err != nil {
		return res, err
	}

	// Tenta apagar o arquivo
	if replace != "" {
		replace = upload_path + "/" + replace
		if _, err := os.Stat(replace); err == nil {
			os.Remove(replace)
		}
	}

	res.Filename = filename
	res.OriginalName = handler.Filename
	res.Size = fileSize

	return res, nil
}
