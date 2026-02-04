package scanner

import "strings"

var ouiData = `
00:1A:2B,Acme Corp
00:1B:63,Apple Inc.
00:1C:B3,Apple Inc.
00:1D:D9,Apple Inc.
00:1E:C2,Apple Inc.
00:1F:5B,Apple Inc.
00:21:E9,Apple Inc.
00:22:41,Apple Inc.
00:23:32,Apple Inc.
00:25:00,Apple Inc.
00:26:BB,Apple Inc.
00:03:93,Microsoft
00:0D:3A,Microsoft
00:15:5D,Microsoft
28:18:78,Microsoft
7C:1E:52,Microsoft
F0:27:65,Microsoft
00:09:5B,Dell Inc.
00:14:22,Dell Inc.
00:1B:21,Dell Inc.
00:1C:23,Dell Inc.
00:1D:09,Dell Inc.
00:1E:C9,Dell Inc.
00:21:70,Dell Inc.
00:24:E8,Dell Inc.
B8:AC:6F,Dell Inc.
3C:97:0E,Dell Inc.
00:08:74,Intel Corporate
00:0E:0C,Intel Corporate
00:13:20,Intel Corporate
00:15:17,Intel Corporate
00:16:6F,Intel Corporate
00:1B:21,Intel Corporate
00:1C:C0,Intel Corporate
00:1F:3B,Intel Corporate
00:21:6A,Intel Corporate
00:22:FB,Intel Corporate
00:24:D7,Intel Corporate
00:26:C6,Intel Corporate
3C:07:54,Intel Corporate
8C:DC:D4,Intel Corporate
A0:88:B4,Intel Corporate
B4:96:91,Intel Corporate
D4:AE:52,Intel Corporate
00:11:24,HP
00:14:38,HP
00:15:60,HP
00:16:35,HP
00:17:08,HP
00:18:71,HP
00:19:BB,HP
00:1A:4B,HP
00:1B:78,HP
00:1C:C4,HP
00:1D:09,HP
00:1E:0B,HP
00:1F:29,HP
00:23:7D,HP
3C:D9:2B,HP
F0:92:1C,HP
00:1F:E1,Samsung Electronics
00:22:58,Samsung Electronics
00:24:54,Samsung Electronics
00:26:5E,Samsung Electronics
00:3D:E5,Samsung Electronics
08:37:3D,Samsung Electronics
10:1B:54,Samsung Electronics
14:99:E2,Samsung Electronics
18:3E:EF,Samsung Electronics
1C:AF:F7,Samsung Electronics
2C:44:01,Samsung Electronics
30:07:4D,Samsung Electronics
3C:5A:B4,Samsung Electronics
40:4E:36,Samsung Electronics
44:5D:5E,Samsung Electronics
4C:32:75,Samsung Electronics
50:32:75,Samsung Electronics
58:1F:AA,Samsung Electronics
5C:49:7D,Samsung Electronics
60:6B:FF,Samsung Electronics
64:1C:AE,Samsung Electronics
68:37:E9,Samsung Electronics
70:F0:87,Samsung Electronics
74:45:8A,Samsung Electronics
78:BD:BC,Samsung Electronics
7C:1C:4E,Samsung Electronics
88:32:9B,Samsung Electronics
8C:77:12,Samsung Electronics
90:00:DB,Samsung Electronics
94:65:2D,Samsung Electronics
98:51:EA,Samsung Electronics
9C:30:5B,Samsung Electronics
A0:0B:BA,Samsung Electronics
A4:50:46,Samsung Electronics
A8:06:00,Samsung Electronics
AC:5F:3E,Samsung Electronics
B0:EC:71,Samsung Electronics
B4:EF:39,Samsung Electronics
B8:5A:73,Samsung Electronics
BC:14:EF,Samsung Electronics
C0:BD:D1,Samsung Electronics
C4:43:8F,Samsung Electronics
C8:2A:14,Samsung Electronics
CC:2D:E0,Samsung Electronics
D0:C5:D3,Samsung Electronics
D4:7C:44,Samsung Electronics
D8:1E:DD,Samsung Electronics
DC:A6:32,Samsung Electronics
E0:CB:4E,Samsung Electronics
E4:40:E2,Samsung Electronics
E8:50:8B,Samsung Electronics
EC:1F:72,Samsung Electronics
F0:05:1A,Samsung Electronics
F4:5C:89,Samsung Electronics
F8:04:2E,Samsung Electronics
FC:A1:3E,Samsung Electronics
00:17:C8,Netgear
00:1B:2F,Netgear
00:24:B2,Netgear
00:26:F2,Netgear
2C:30:33,Netgear
9C:3D:CF,Netgear
A0:21:B7,Netgear
B0:39:56,Netgear
C0:25:E9,Netgear
C4:04:15,Netgear
E0:91:F5,Netgear
00:05:69,Cisco Systems
00:08:2F,Cisco Systems
00:0B:46,Cisco Systems
00:0D:65,Cisco Systems
00:0F:35,Cisco Systems
00:12:43,Cisco Systems
00:14:F1,Cisco Systems
00:17:95,Cisco Systems
00:1B:D4,Cisco Systems
00:1F:9B,Cisco Systems
00:22:BD,Cisco Systems
00:25:9C,Cisco Systems
00:27:0D,Cisco Systems
00:40:96,Cisco Systems
00:50:56,VMware
00:0C:29,VMware
00:1C:14,VMware
00:05:69,Cisco Systems
00:1A:A0,ASUSTek
00:1B:FC,ASUSTek
00:1E:8C,ASUSTek
00:22:15,ASUSTek
00:24:8C,ASUSTek
00:26:18,ASUSTek
10:7B:44,ASUSTek
18:31:BF,ASUSTek
20:CF:30,ASUSTek
30:5A:3A,ASUSTek
38:2C:4A,ASUSTek
40:16:7E,ASUSTek
50:46:5D,ASUSTek
60:A4:4C,ASUSTek
70:4D:7B,ASUSTek
80:FA:5B,ASUSTek
90:E6:BA,ASUSTek
A0:36:BC,ASUSTek
B0:83:FE,ASUSTek
C0:BD:D1,ASUSTek
D0:17:C2,ASUSTek
E0:CB:4E,ASUSTek
F0:0D:09,ASUSTek
F4:6D:04,ASUSTek
FC:34:97,ASUSTek
00:0F:B5,Linksys
00:1D:7E,Linksys
00:22:6B,Linksys
00:25:9C,Linksys
00:18:F8,Cisco-Linksys
00:1E:E5,TP-Link
00:1F:3B,TP-Link
00:23:CD,TP-Link
00:25:9C,TP-Link
28:EE:52,TP-Link
30:B5:C2,TP-Link
34:E8:94,TP-Link
50:C7:BF,TP-Link
60:E3:27,TP-Link
70:4F:57,TP-Link
74:DA:38,TP-Link
78:8A:20,TP-Link
90:9A:4A,TP-Link
98:DA:C4,TP-Link
A0:8C:FD,TP-Link
B0:BE:76,TP-Link
C0:C9:E3,TP-Link
D4:5D:64,TP-Link
E8:DE:27,TP-Link
F4:83:CD,TP-Link
00:11:32,Aruba Networks
00:1F:45,Aruba Networks
00:24:6C,Aruba Networks
3C:7C:3F,Aruba Networks
D8:C7:C8,Aruba Networks
00:04:0E,Axis Communications
00:0F:13,Axis Communications
00:13:45,Axis Communications
00:1B:63,Axis Communications
AC:CC:8E,Axis Communications
00:11:6B,Juniper Networks
00:12:17,Juniper Networks
00:13:21,Juniper Networks
00:16:CF,Juniper Networks
00:1F:12,Juniper Networks
00:22:41,Juniper Networks
00:23:9C,Juniper Networks
00:25:2F,Juniper Networks
00:90:69,Juniper Networks
00:1D:BA,Ubiquiti
24:A4:3C,Ubiquiti
68:72:51,Ubiquiti
74:83:C2,Ubiquiti
78:8A:20,Ubiquiti
7C:11:BE,Ubiquiti
AC:8B:A9,Ubiquiti
B4:FB:E4,Ubiquiti
C0:4A:00,Ubiquiti
D0:21:F9,Ubiquiti
E0:63:DA,Ubiquiti
F0:9F:C2,Ubiquiti
00:1C:42,Parallels
00:26:BB,Apple Inc.
00:27:EB,Raspberry Pi Foundation
B8:27:EB,Raspberry Pi Foundation
DC:A6:32,Raspberry Pi Trading
E4:5F:01,Raspberry Pi Trading
DC:A6:32,Raspberry Pi Trading
00:18:DE,Huawei
00:1E:10,Huawei
00:1F:9B,Huawei
00:25:9C,Huawei
00:26:7C,Huawei
00:27:19,Huawei
00:1A:1B,LG Electronics
00:1C:62,LG Electronics
00:1E:75,LG Electronics
00:22:A9,LG Electronics
00:26:E8,LG Electronics
00:1B:63,LG Electronics
00:13:46,Sony Corporation
00:14:A5,Sony Corporation
00:16:FE,Sony Corporation
00:19:C5,Sony Corporation
00:1B:FB,Sony Corporation
00:1D:0F,Sony Corporation
00:1E:45,Sony Corporation
00:1F:24,Sony Corporation
00:23:CD,Sony Corporation
00:24:21,Sony Corporation
00:1D:E4,Nintendo
00:19:1D,Nintendo
00:1F:32,Nintendo
00:22:4D,Nintendo
00:23:CC,Nintendo
00:25:D3,Nintendo
00:1D:60,Amazon Technologies
00:1D:BB,Amazon Technologies
00:1F:3B,Amazon Technologies
18:74:2E,Amazon Technologies
30:23:03,Amazon Technologies
44:65:0D,Amazon Technologies
68:37:E9,Amazon Technologies
84:0B:2D,Amazon Technologies
A0:02:DC,Amazon Technologies
B4:7C:9C,Amazon Technologies
D0:3E:5C,Amazon Technologies
F0:27:65,Amazon Technologies
F4:CF:A2,Amazon Technologies
F8:1E:DF,Amazon Technologies
FC:65:DE,Amazon Technologies
00:0E:58,Google
00:16:6C,Google
00:1A:11,Google
00:1C:42,Google
00:1E:C2,Google
3C:5A:B4,Google
48:D6:D5,Google
6C:56:97,Google
7C:FF:4D,Google
8C:0D:76,Google
9C:4A:7B,Google
A4:77:33,Google
AC:63:BE,Google
BC:F5:AC,Google
C0:D0:12,Google
CC:2D:E0,Google
D8:EB:97,Google
E4:5F:01,Google
F4:F5:D8,Google
FC:FB:FB,Google
`

func loadOUI() map[string]string {
	lookup := make(map[string]string)
	for _, line := range strings.Split(ouiData, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ",", 2)
		if len(parts) != 2 {
			continue
		}
		prefix := normalizeMAC(parts[0])
		lookup[prefix] = strings.TrimSpace(parts[1])
	}
	return lookup
}

func ouiVendor(mac string, lookup map[string]string) string {
	if mac == "" {
		return ""
	}
	prefix := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(mac), "-", ":"))
	if len(prefix) >= 8 {
		prefix = prefix[:8]
	}
	return lookup[strings.ToLower(prefix)]
}
