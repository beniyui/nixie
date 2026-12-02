package config

var ServerList = ServerListBody{
	TEST:   serverArg{ID: "TEST", TEXT: "開発中だよ"},
	DENSU:  serverArg{ID: "DENS", TEXT: "臀"},
	CBA:    serverArg{ID: "CBA_", TEXT: "カキヤ女の子説-第一人者"},
	CHAN:   serverArg{ID: "CHAN", TEXT: "ヤニカス卒業"},
	KINAKO: serverArg{ID: "KINA", TEXT: "きな臭い玉"},
}

type Context struct {
	ServerID ServerID
}

type ServerListBody struct {
	TEST   serverArg
	DENSU  serverArg
	CBA    serverArg
	CHAN   serverArg
	KINAKO serverArg
}

type ServerID string

type serverArg struct {
	ID   ServerID
	TEXT string
}
