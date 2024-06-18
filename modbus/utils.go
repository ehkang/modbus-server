package modbus

import (
	"errors"
	"fmt"
	"strconv"
)

// uint8ArrayToBinary uint8值的数组转换为二进制数组
func uint8ArrayToBinary(data []byte) []byte {
	bytes := make([]byte, 0)
	for i := 0; i < len(data); i++ {
		bytes = append(bytes, uint8ToBinaryBytes(data[i])...)
	}
	return bytes
}

// uint8ToBinaryBytes 将一个uint8值转换为表示其二进制形式的[]byte切片
func uint8ToBinaryBytes(u uint8) []byte {
	binary := make([]byte, 8) // 创建一个长度为8的切片来存储二进制字符
	// 遍历uint8的每一位，并转换为'0'或'1'
	for i := 0; i <= 7; i++ {
		bit := (u >> uint(i)) & 1                  // 获取当前位的值（0或1）
		binary[i] = strconv.Itoa(int(bit))[0] - 48 // 将0或1转换为byte并存储在切片中
	}
	return binary
}

// binaryBytesToUint8 将不定长度的字节数组转换为uint8数组
func binaryBytesToUint8(binaryBytes []byte) ([]byte, error) {
	if len(binaryBytes)%8 > 0 {
		//不足整8，补足8
		binaryBytes = append(binaryBytes, make([]byte, 8-len(binaryBytes)%8)...)
	}
	singleByte2Byte := func(byte8 []byte) (uint8, error) {
		var result uint8
		for i := len(byte8) - 1; i >= 0; i-- {
			bit := byte8[i]
			if bit != 0 && bit != 1 {
				return 0, fmt.Errorf("invalid binary value at index %d: %d", i, bit)
			}
			result = (result << 1) | bit // 左移并添加新的位
		}
		return result, nil
	}
	var result []uint8
	for i := 0; i < len(binaryBytes); i += 8 {
		bit8 := binaryBytes[i : i+8]
		byte, err := singleByte2Byte(bit8)
		if err != nil {
			return nil, errors.New("二进制转uint8错误," + err.Error())
		}
		result = append(result, byte)
	}
	return result, nil
}
