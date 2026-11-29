package utilhub

import (
	"fmt"           // Provides formatted I/O functions, such as printing and formatting strings.
	"path/filepath" // Provides functions for manipulating file paths in a platform-independent way.
)

// AutoConfig is a type constraint for struct types that store default configuration values used in automated testing.
// (自动预设配置)
type AutoConfig any

// AutoConfigType is a struct for BpTree automatic unit test configuration.
type AutoConfigType struct {
	Record struct { // Record contains configurations related to test record storage.
		RecordPath      string `json:"recordPath" default:"/temp/test_record"` // TestRecordPath specifies the directory path where test records will be saved.
		RecordDate      string `json:"recordDate" default:"0000-00-00"`        // Manual testing requires specifying the previous test date.
		RecordFile      string `json:"recordFile" default:"empty"`             // testing requires specifying the previous test record file.
		IsInsideProject bool   `json:"isInsideProject" default:"true"`         // IsInsideProject indicates whether the test records are stored inside the project directory.
	} `json:"record"`
	Parameters struct { // Parameters contains configurations for test execution parameters.
		RandomQuantityLimit          int64 `json:"randomQuantityLimit" default:"7500000"`     // RandomQuantityLimit represents the number of elements to be generated for random testing.
		RandomMin                    int64 `json:"randomMin" default:"10"`                    // RandomMin represents the minimum value for generating random numbers.
		RandomHitCollisionPercentage int64 `json:"randomHitCollisionPercentage" default:"70"` // Random number hit collision percentage.
		// Calculate the maximum random value.
		// randomQuantityLimit/randomHitCollisionPercentage*100 + randomMin = randomMax
		// 7500000 / 70 * 100 + 10 = 10714295
		RandomMax int64 `json:"randomMax" default:"10714295"` // RandomMax represents the maximum value for generating random numbers.
		BpWidth   []int `json:"bpWidth" default:"3,4,5,6,7"`
	} `json:"parameters"`
	PoolStage struct { // This is primarily used to test boundary conditions.
		MinRemovals       int64 `json:"minRemovals" default:"5"`        // Lower bound of items to remove in this stage.
		MaxRemovals       int64 `json:"maxRemovals" default:"50"`       // Upper bound of items to remove in this stage.
		MinPreserveInPool int64 `json:"minPreserveInPool" default:"10"` // Lower bound of items to remain in the pool after this stage.
		MaxPreserveInPool int64 `json:"maxPreserveInPool" default:"20"` // Upper bound of items to remain in the pool after this stage.
	} `json:"poolStage"`
	CyclicStress struct { // metal fatigue style endurance test.
		CyclicStressCount int `json:"cyclicStressCount" default:"10"` // Number of fatigue test cycles.
	} `json:"cyclicStress"`
}

// ParseAuto loads the default configuration for automated testing from struct tags and applies it to the provided struct.
func ParseAuto(autoConfig *TestProcessConfigType) (err error) {
	// Prepare the variable outside the closure function.
	var cfgFile AutoConfig = new(AutoConfigType)
	var projectPath, file string

	// Use sync.Once to prevent the setting from being overwritten.
	_onesAutoConfig.Do(func() {

		// INFO => Load the preset values first. (载入预设值)

		// Get the default configuration directory.
		projectPath, err = GetProjectDir(filepath.Join(ProjectName))
		if err != nil {
			return
		}

		// Get the struct name to use as the filename. (载入档名)
		file, err = GetStructName(&cfgFile)
		if err != nil {
			return
		}

		// Load the original configuration from the file. (载入预设值)
		err = parseCommon(filepath.Join(projectPath, "config", file+".json"), cfgFile)

		// applyDefaults applies the default values from struct tags to the provided config. (主要填入预设值逻辑)
		if err = applyDefaults(cfgFile); err != nil {
			return
		}

		// INFO => Then proceed with the modifications. (再进行修改)

		// If the record is configured to be inside the project directory, prepend the project path to the test record path.
		if cfgFile.(*AutoConfigType).Record.IsInsideProject == true {
			cfgFile.(*AutoConfigType).Record.RecordPath = filepath.Join(projectPath, cfgFile.(*AutoConfigType).Record.RecordPath)
		}

		// When the mechanism is set to automatic, the test subdirectory will automatically be set to the current date.
		cfgFile.(*AutoConfigType).Record.RecordDate = TestTimeString("2006-01-02", "Asia/Shanghai")

		// HACK => For a B Plus Tree, you can specify the branching factor here and test each case one by one.
		cfgFile.(*AutoConfigType).Parameters.BpWidth = []int{3, 10, 13, 18, 19} // 指定分叉因子

		// Copy all Parameters from cfgFile to autoConfig.
		autoConfig.Record = cfgFile.(*AutoConfigType).Record
		autoConfig.Parameters = cfgFile.(*AutoConfigType).Parameters
		autoConfig.PoolStage = cfgFile.(*AutoConfigType).PoolStage
		autoConfig.CyclicStress = cfgFile.(*AutoConfigType).CyclicStress
	})

	// Return nil to indicate the operation completed successfully.
	return err
}

// GetAutoConfig 󰡱 parses and returns the auto-configuration, panicking if parsing fails.
func GetAutoConfig() TestProcessConfigType {
	// Parse the auto-configuration into the global config instance.
	if err := ParseAuto(&_autoConfig); err != nil {
		fmt.Printf("autoParseErr after init: %v\n", err)
		panic(err)
	}

	// Return the initialized configuration.
	return _autoConfig
}
