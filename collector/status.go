package collector

// https://datatracker.ietf.org/doc/html/rfc8056#section-2
var knownStatuses = map[string]int{
	"add_period":                 0,
	"auto_renew_period":          0,
	"client_delete_prohibited":   0,
	"client_hold":                0,
	"client_renew_prohibited":    0,
	"client_transfer_prohibited": 0,
	"client_update_prohibited":   0,
	"inactive":                   0,
	"associated":                 0,
	"ok":                         0,
	"pending_create":             0,
	"pending_delete":             0,
	"pending_renew":              0,
	"pending_restore":            0,
	"pending_transfer":           0,
	"pending_update":             0,
	"redemption_period":          0,
	"renew_period":               0,
	"server_delete_prohibited":   0,
	"server_renew_prohibited":    0,
	"server_transfer_prohibited": 0,
	"server_update_prohibited":   0,
	"server_hold":                0,
	"transfer_period":            0,
}
