package file

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"

	"github.com/base_lib/base_lib/z_base/ljlog"
)

func ReadConfigFile(config interface{}, path string) error {
	ljlog.Log("ReadConfigFile", fmt.Sprintf("开始读取配置文件：%s", path))
	file, err := os.OpenFile(path, os.O_RDONLY, 0666)
	if err != nil {
		ljlog.LogError("ReadConfigFile", "OpenFile: "+err.Error())
		return err
	}
	defer file.Close()

	str, err := ioutil.ReadAll(file)
	if err != nil {
		ljlog.LogError("ReadConfigFile", "ReadAll: "+err.Error())
		return err
	}

	if err = json.Unmarshal(str, config); err != nil {
		ljlog.LogError("ReadConfigFile", "Unmarshal: "+err.Error())
		return err
	}
	ljlog.Log("ReadConfigFile", fmt.Sprintf("读取配置文件成功: %s", path))
	return nil
}
