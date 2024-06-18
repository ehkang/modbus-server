package modbus

type mBAPHeader struct {
	TransactionID uint16 //事务ID高低位
	ProtocolID    uint16 //协议标识符
	Length        uint16 //数据长度，不包括MBAP Header的长度
	//UnitID        uint8  //单元标识符 设备地址
}
