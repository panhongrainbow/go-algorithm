package utilhub

// ForceReloadAutoTest ⛏️ forces the configuration to be reloaded for testing.
func ForceReloadAutoTest() {
	_autoConfig = TestProcessConfigType{}
	_autoParseErr = ParseAuto(&_autoConfig)
}

func SetAutoRandomQuantityLimit(value int64) {
	_autoConfig.Parameters.RandomQuantityLimit = value
}

func GetAutoRandomQuantityLimit() int64 {
	return _autoConfig.Parameters.RandomQuantityLimit
}
