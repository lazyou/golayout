package enum

const (
	Monday    = iota + 1 // iota 从 0 开始，+1 后 Monday 为 1
	Tuesday              // 2
	Wednesday            // 3
	Thursday             // 4
	Friday               // 5
	Saturday             // 6
	Sunday               // 7
)

var Weeks = []int{
	Monday,
	Tuesday,
	Wednesday,
	Thursday,
	Friday,
	Saturday,
	Sunday,
}
