package main

import (
	"compress/gzip"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	compressPtr := flag.Bool("c", false, "Comprimir el archivo de entrada")
	decompressPtr := flag.Bool("d", false, "Descomprimir el archivo de entrada")
	inputPtr := flag.String("i", "", "Ruta del archivo de entrada (requerido)")
	outputPtr := flag.String("o", "", "Ruta del archivo de salida (opcional)")

	flag.Parse()

	if *inputPtr == "" {
		fmt.Println("Error: Debes especificar un archivo de entrada con -i")
		flag.Usage()
		os.Exit(1)
	}

	if *compressPtr == *decompressPtr {
		fmt.Println("Error: Debes elegir -c (comprimir) o -d (descomprimir), pero no ambas.")
		flag.Usage()
		os.Exit(1)
	}

	var actualOutput string
	if *outputPtr != "" {
		actualOutput = *outputPtr
	} else {
		if *compressPtr {
			actualOutput = *inputPtr + ".gz"
		} else {
			if strings.HasSuffix(*inputPtr, ".gz") {
				actualOutput = strings.TrimSuffix(*inputPtr, ".gz")
			} else {
				actualOutput = *inputPtr + ".descompressed"
			}
		}
	}

	fmt.Printf("Operación %s\n", func() string {
		if *compressPtr {
			return "Comprimir"
		}
		return "Descomprimir"
	}())
	fmt.Printf("Archivo de entrada: %s\n", *inputPtr)
	fmt.Printf("Archivo de salida: %s\n", actualOutput)

	var err error
	if *compressPtr {
		err = compressFile(*inputPtr, actualOutput)
		if err == nil {
			fmt.Println("Archivo comprimido exitosamente.")
		}
	} else {
		err = decompressFile(*inputPtr, actualOutput)
		if err != nil {
			fmt.Println("Archivo descomprimido existosamente.")
		}
	}

	if err != nil {
		fmt.Printf("Error durante la operación %v\n", err)
		os.Exit(1)
	}
}

func compressFile(srcPath, desPath string) error {
	srcFile, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("no se pudo abrir el archivo de origen %q: %w", srcPath, err)
	}
	defer srcFile.Close()

	destFile, err := os.Create(desPath)
	if err != nil {
		return fmt.Errorf("no se pudo crear el archivo de destino %q: %w", desPath, err)
	}
	defer destFile.Close()

	gzipWriter := gzip.NewWriter(destFile)
	defer gzipWriter.Close()

	_, err = io.Copy(gzipWriter, srcFile)
	if err != nil {
		return fmt.Errorf("error al copiar/comprimir datos: %w", err)
	}

	return nil
}

func decompressFile(srcPath, desPath string) error {
	srcFile, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("no se pudo abrir el archivo GZIP de origen %q: %w", srcPath, err)
	}
	defer srcFile.Close()

	gzipReader, err := gzip.NewReader(srcFile)
	if err != nil {
		return fmt.Errorf("no se pudo crear el lector GZIP para %q: %w", srcPath, err)
	}
	defer gzipReader.Close()

	destFile, err := os.Create(desPath)
	if err != nil {
		return fmt.Errorf("no se pudo crear el archivo de destino %q: %w", desPath, err)
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, gzipReader)
	if err != nil {
		return fmt.Errorf("error al copiar/descomprimir datos: %w", err)
	}
	return nil
}
