package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"strconv"
)

const (
	// IP-адрес и порт
	plcIP   = "192.168.0.1"
	plcPort = 102
)

func main() {
	// Подключаемся к PLC
	strCon := plcIP + ":" + strconv.Itoa(plcPort)
	conn, err := net.Dial("tcp", strCon)
	if err != nil {
		log.Fatal("Ошибка подключения: ", err)
	}
	defer func() {
		_ = conn.Close()
	}()

	// Формирование пакета для чтения DB (Data Block)
	request := createReadRequest(1, 0, 10) // DB номер, начальный адрес, количество байтов
	_, err = conn.Write(request)
	if err != nil {
		log.Fatal("Ошибка при отправке запроса: ", err)
	}

	// Чтение ответа
	response := make([]byte, 1024)
	_, err = conn.Read(response)
	if err != nil {
		log.Fatal("Ошибка при чтении ответа: ", err)
	}

	// Обработка ответа
	data := parseResponse(response)
	fmt.Printf("Данные из DB: %v\n", data)
}

// createReadRequest формирование запроса для чтения блока данных PLC
func createReadRequest(dbNumber, startAddress, length int) []byte {
	request := make([]byte, 16)                                    // Размер пакета запроса
	request[0] = 0x03                                              // Функция S7 Read
	request[1] = 0x00                                              // Идентификатор
	request[2] = 0x00                                              // Общая длина
	request[3] = 0x1A                                              // Длина заголовка
	binary.BigEndian.PutUint16(request[4:6], uint16(dbNumber))     // DB номер
	binary.BigEndian.PutUint16(request[6:8], uint16(startAddress)) // Начальный адрес
	binary.BigEndian.PutUint16(request[8:10], uint16(length))      // Длина чтения
	request[10] = 0x02                                             // Флаг: чтение из DB

	// Заполнение дополнительных полей, таких как контрольная сумма и т.д.
	// Зависит от реализации протокола

	return request
}

// parseResponse обработка ответа от PLC
func parseResponse(response []byte) []byte {
	// Извлечение данных из ответа.
	// Этот код нужно дополнить согласно формату ответа PLC
	startIndex := 10 // Начало данных после заголовка
	length := len(response)

	if length < startIndex {
		return nil // Нет данных
	}
	return response[startIndex:length] // Возвращаем только данные
}
