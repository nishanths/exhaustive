// Based on code from the standard Go library.
// See LICENSE file for details.

package nobitwise

type FileMode uint32 // want FileMode:"^permittedtype$" FileMode:"^enumerated$" FileMode:"^elements:ModePerm = 511$"

const (
	ModeDir        FileMode = 1 << (32 - 1 - iota) // want ModeDir:"^constantvalue:bi$"
	ModeAppend                                     // want ModeAppend:"^constantvalue:bi$"
	ModeExclusive                                  // want ModeExclusive:"^constantvalue:bi$"
	ModeTemporary                                  // want ModeTemporary:"^constantvalue:bi$"
	ModeSymlink                                    // want ModeSymlink:"^constantvalue:bi$"
	ModeDevice                                     // want ModeDevice:"^constantvalue:bi$"
	ModeNamedPipe                                  // want ModeNamedPipe:"^constantvalue:bi$"
	ModeSocket                                     // want ModeSocket:"^constantvalue:bi$"
	ModeSetuid                                     // want ModeSetuid:"^constantvalue:bi$"
	ModeSetgid                                     // want ModeSetgid:"^constantvalue:bi$"
	ModeCharDevice                                 // want ModeCharDevice:"^constantvalue:bi$"
	ModeSticky                                     // want ModeSticky:"^constantvalue:bi$"
	ModeIrregular                                  // want ModeIrregular:"^constantvalue:bi$"

	ModeType = ModeDir | ModeSymlink | ModeNamedPipe | ModeSocket | ModeDevice | ModeCharDevice | ModeIrregular // want ModeType:"^constantvalue:bi$"

	ModePerm FileMode = 0777 // want ModePerm:"^enumerated$" ModePerm:"^elementof:FileMode$" ModePerm:"^constantvalue:--$"
)
