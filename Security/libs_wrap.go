//go:build cgo
// +build cgo

package Security

/*
#cgo LDFLAGS: -L${SRCDIR}/../libs -lsecurity
#include <stdlib.h>

// 声明 Rust 导出的函数
int   is_allowed_ip(const char* ip);
char* sig_with_hmac(const char* cmd_str, const char* secret_key);
char* get_hmac_from_packet(const char* data_receive, const char* secret_key);
void  free_string(char* s);
*/
import "C"
import "unsafe"

func SigWithHmac(cmd, key string) string {
	cCmd := C.CString(cmd)
	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cCmd))
	defer C.free(unsafe.Pointer(cKey))

	result := C.sig_with_hmac(cCmd, cKey)
	defer C.free_string(result)
	return C.GoString(result)
}

func GetHmacFromPacket(packet, key string) string {
	cPacket := C.CString(packet)
	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cPacket))
	defer C.free(unsafe.Pointer(cKey))

	result := C.get_hmac_from_packet(cPacket, cKey)
	defer C.free_string(result)
	return C.GoString(result)
}

func IsAllowedIP(ip string) bool {
	cIP := C.CString(ip)
	defer C.free(unsafe.Pointer(cIP))

	result := C.is_allowed_ip(cIP)
	return result != 0 // C语言中的bool类型，非零表示true
}
