// Based on code from the standard Go library.
// See LICENSE file for details.

package iotavalue

type FileMode uint32 // want FileMode:"^permittedtype$" FileMode:"^enumerated$" FileMode:"^elements:ModeDir = 2147483648, ModeAppend = 1073741824, ModeExclusive = 536870912, ModeTemporary = 268435456, ModeSymlink = 134217728, ModeDevice = 67108864, ModeNamedPipe = 33554432, ModeSocket = 16777216, ModeSetuid = 8388608, ModeSetgid = 4194304, ModeCharDevice = 2097152, ModeSticky = 1048576, ModeIrregular = 524288, ModeType = 2401763328$"

const (
	ModeDir        FileMode = 1 << (32 - 1 - iota) // want ModeDir:"^enumerated$"         ModeDir:"^elementof:FileMode$"         ModeDir:"^constantvalue:bi$"
	ModeAppend                                     // want ModeAppend:"^enumerated$"      ModeAppend:"^elementof:FileMode$"      ModeAppend:"^constantvalue:bi$"
	ModeExclusive                                  // want ModeExclusive:"^enumerated$"   ModeExclusive:"^elementof:FileMode$"   ModeExclusive:"^constantvalue:bi$"
	ModeTemporary                                  // want ModeTemporary:"^enumerated$"   ModeTemporary:"^elementof:FileMode$"   ModeTemporary:"^constantvalue:bi$"
	ModeSymlink                                    // want ModeSymlink:"^enumerated$"     ModeSymlink:"^elementof:FileMode$"     ModeSymlink:"^constantvalue:bi$"
	ModeDevice                                     // want ModeDevice:"^enumerated$"      ModeDevice:"^elementof:FileMode$"      ModeDevice:"^constantvalue:bi$"
	ModeNamedPipe                                  // want ModeNamedPipe:"^enumerated$"   ModeNamedPipe:"^elementof:FileMode$"   ModeNamedPipe:"^constantvalue:bi$"
	ModeSocket                                     // want ModeSocket:"^enumerated$"      ModeSocket:"^elementof:FileMode$"      ModeSocket:"^constantvalue:bi$"
	ModeSetuid                                     // want ModeSetuid:"^enumerated$"      ModeSetuid:"^elementof:FileMode$"      ModeSetuid:"^constantvalue:bi$"
	ModeSetgid                                     // want ModeSetgid:"^enumerated$"      ModeSetgid:"^elementof:FileMode$"      ModeSetgid:"^constantvalue:bi$"
	ModeCharDevice                                 // want ModeCharDevice:"^enumerated$"  ModeCharDevice:"^elementof:FileMode$"  ModeCharDevice:"^constantvalue:bi$"
	ModeSticky                                     // want ModeSticky:"^enumerated$"      ModeSticky:"^elementof:FileMode$"      ModeSticky:"^constantvalue:bi$"
	ModeIrregular                                  // want ModeIrregular:"^enumerated$"   ModeIrregular:"^elementof:FileMode$"   ModeIrregular:"^constantvalue:bi$"

	ModeType = ModeDir | ModeSymlink | ModeNamedPipe | ModeSocket | ModeDevice | ModeCharDevice | ModeIrregular // want ModeType:"^enumerated$" ModeType:"^elementof:FileMode$" ModeType:"^constantvalue:bi$"

	ModePerm FileMode = 0777 // want ModePerm:"^constantvalue:--$"
)
