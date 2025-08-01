package helper

type Helper struct {
}

func New() *Helper {
	return &Helper{}
}

// StrInArray 接收器省去名字: 只指定接收器的类型，而不必给它起名字，只要你在方法内部【不需要引用这个接收器实例】
// 接收器无名字 —— 干净、明确表达“不需要实例” - 常用于 工具类（Utility）结构体
func (Helper) StrInArray(needle string, haystack []string) bool {
	for _, v := range haystack {
		if v == needle {
			return true
		}
	}
	return false
}
