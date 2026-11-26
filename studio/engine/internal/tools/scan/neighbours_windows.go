//go:build windows

package scan

import (
	"encoding/binary"
	"syscall"
	"unsafe"
)

var procGetIpNetTable = syscall.NewLazyDLL("iphlpapi.dll").NewProc("GetIpNetTable")

// ipNetRowSize is sizeof(MIB_IPNETROW): index, MAC length, MAC[8], address, type.
const ipNetRowSize = 24

// readNeighbours is GetIpNetTable's dynamic and static entries with a hardware address: the
// devices Windows has recently talked to. Reading it sends nothing on the network.
func readNeighbours() map[string]bool {
	size := uint32(0)
	procGetIpNetTable.Call(0, uintptr(unsafe.Pointer(&size)), 0)
	if size < 4 || size > 4<<20 {
		return nil
	}
	buffer := make([]byte, size)
	if result, _, _ := procGetIpNetTable.Call(uintptr(unsafe.Pointer(&buffer[0])), uintptr(unsafe.Pointer(&size)), 0); result != 0 {
		return nil
	}
	count := int(binary.LittleEndian.Uint32(buffer))
	known := map[string]bool{}
	for index := 0; index < count && 4+(index+1)*ipNetRowSize <= len(buffer); index++ {
		row := buffer[4+index*ipNetRowSize:]
		macLength, kind := binary.LittleEndian.Uint32(row[4:]), binary.LittleEndian.Uint32(row[20:])
		if macLength == 0 || (kind != 3 && kind != 4) { // 3 dynamic, 4 static
			continue
		}
		address := row[16:20] // network byte order
		known[format(uint32(address[0])<<24|uint32(address[1])<<16|uint32(address[2])<<8|uint32(address[3]))] = true
	}
	return known
}
