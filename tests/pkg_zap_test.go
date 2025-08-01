package tests

import "testing"

func TestZapSugar(t *testing.T) {
	// 优化 zap 按天分割
	// 优化日志 ts 的可读性
	sugarLog := testDi.Logger.Sugar()
	sugarLog.Debugf("debug message age is %d, agender is %s", 19, "man")
	sugarLog.Info("Info() uses sprint")
	sugarLog.Infof("Infof() uses %s", "sprintf")
	sugarLog.Error("Error() uses sprint")
	sugarLog.Errorf("Errorf() uses %s", "sprintf")
	sugarLog.Infow("Infow() allows tags", "name", "Legolas", "type", 1)
}
