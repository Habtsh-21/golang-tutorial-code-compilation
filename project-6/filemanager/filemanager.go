package filemanager

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"time"
)

type Filemanager struct {
	InputPath  string
	OutputPath string 
}


func (fm Filemanager) ReadFile() ([]string, error) {
	file, err := os.Open(fm.InputPath)
	if err != nil {
		return nil, errors.New("couldn't Open the file")
	}
    time.Sleep(3 * time.Second)
	scanner := bufio.NewScanner(file)
	var results []string

	for scanner.Scan() {
		results = append(results, scanner.Text())
	}
	err = scanner.Err()
	if err != nil {
		file.Close()
		return nil, errors.New("couldn't Read the file")
	}
	return results, nil
}

func (fm Filemanager) WriteResult(data any) error {

	file, err := os.Create(fm.OutputPath)

	if err != nil {
		return err
	}
	encoder := json.NewEncoder(file)
	err = encoder.Encode(data)

	if err != nil {
		return err
	}

	file.Close()

	return nil

}

func New(inputPath, outputPath string) Filemanager {
	return Filemanager{
		InputPath:  inputPath,
		OutputPath: outputPath,
	}
}
