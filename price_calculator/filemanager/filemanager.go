package filemanager

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
)

type FileManager struct {
	InputFilePath  string
	OutputFilePath string
}

func New(inputPath, outputPath string) *FileManager {
	return &FileManager{
		InputFilePath:  inputPath,
		OutputFilePath: outputPath,
	}
}

func (fm *FileManager) ReadLines() ([]string, error) {
	// Open file
	file, err := os.Open(fm.InputFilePath)

	if err != nil {
		return nil, errors.New("Error opening file: " + err.Error())
	}

	defer file.Close()

	// Read lines one-by-one
	scanner := bufio.NewScanner(file)
	lines := []string{}

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	err = scanner.Err()

	if err != nil {
		return nil, errors.New("Error reading file: " + err.Error())
	}

	return lines, nil
}

func (fm *FileManager) WriteJSON(data any) error {
	file, err := os.Create(fm.OutputFilePath)

	if err != nil {
		return errors.New("Failed to created file: " + err.Error())
	}

	defer file.Close()

	encoder := json.NewEncoder(file)
	err = encoder.Encode(data)

	if err != nil {
		return errors.New("Failed to encode JSON: " + err.Error())
	}

	return nil
}
