package utils

import (
	"math"
	"math/rand"
	"time"
)

type Hongbao struct {
	TotalMoney float64 //红包总金额
	Num        float64 //红包数量
	RangeStart float64 //范围开始
	RangeEnd   float64 //范围结束
	//BuilderStrategy string //生成红包策略
	RandFormatType  string  //随机红包剩余规则,Can_Left：不修数据,可以有剩余；No_Left：不能有剩余
	Precision       int     //红包精度,0：生成的红包都是整数，1：生成的红包都是一位小数，以此类推
	PrecisionMinVal float64 //红包进度最小值,Precision=0：红包最小精度值为1，Precision=1：红包最小精度值为0.1，以此类推
}

//生成一个金额
func (hb *Hongbao) GetMoney() float64 {
	allMoney := hb.GetAllMoney()
	if len(allMoney) >= 0 {
		return allMoney[0]
	}
	return 0
}

//生成所有金额
func (hb *Hongbao) GetAllMoney() []float64 {
	hb.PrecisionMinVal = 1 / math.Pow10(hb.Precision)

	if hb.Num == -1 { //没有指定数量
		avg := math.Floor((hb.RangeStart + hb.RangeEnd) / 2) //平均红包金额
		hb.Num = math.Floor(hb.TotalMoney / avg)             //红包个数
	}

	leftMoney := hb.TotalMoney
	data := []float64{}
	for i := 1; i <= int(hb.Num); i++ {
		data = append(data, hb.fx(float64(i)))
		leftMoney -= data[i-1]
	}
	//fmt.Print(leftMoney, data)

	//修数据
	_, okData := hb.format(leftMoney, data)
	okData = shuffle(okData)

	return okData
}

//三角函数，正态分布
func (hb *Hongbao) fx(x float64) float64 {
	x1 := 1.0
	y1 := hb.RangeStart

	//中间点
	x2 := math.Ceil(hb.Num / 1.0 / 2)
	//我的峰值
	y2 := hb.RangeEnd

	//最后点
	x3 := hb.Num
	y3 := hb.RangeStart

	//当x1,x2,x3都是1的时候(竖线)
	if x1 == x2 && x2 == x3 {
		return y2
	}

	// '/_\'三角形状的线性方程
	//'/'部分
	if x1 != x2 && x >= x1 && x <= x2 {
		y := 1.0*(x-x1)/(x2-x1)*(y2-y1) + y1;
		return Round(y, hb.Precision)
	}

	//'\'形状
	if x2 != x3 && x >= x2 && x <= x3 {
		y := 1.0*(x-x2)/(x3-x2)*(y3-y2) + y2
		return Round(y, hb.Precision)
	}
	return 0
}

func (hb *Hongbao) format(leftMoney float64, data []float64) (float64, []float64) {
	//红包剩余是0,无需修数据
	if leftMoney == 0 {
		return leftMoney, data
	}

	//数组为空
	if len(data) < 1 {
		return leftMoney, data
	}

	//如果是可以有剩余，并且leftMoney > 0
	if hb.RandFormatType == "Can_Left" {
		return leftMoney, data
	}

	// 如果还有余钱，则尝试加到小红包里，如果加不进去，则尝试下一个。
	if leftMoney > 0 {
		for {
			if leftMoney <= 0 {
				break;
			}

			found := 0
			for index, value := range data {
				//减少循环优化
				if leftMoney <= 0 {
					break
				}

				//预判
				afterLeftMoney := leftMoney - hb.PrecisionMinVal
				afterVal := value + hb.PrecisionMinVal
				if afterLeftMoney >= 0 && afterVal <= hb.RangeEnd {
					found = 1
					data[index] = Round(afterVal, hb.Precision)
					leftMoney = afterLeftMoney
					////精度
					leftMoney = Round(leftMoney, hb.Precision)
				}
			}

			//如果没有可以加的红包，需要结束,否则死循环
			//也就是会出现每个红包不分钱的情况，比如红包都已经最大值。这时必须在分的时候给予标志，防止死循环。
			if found == 0 {
				break;
			}
		}
	}

	//如果leftMoney < 0 ,说明生成的红包超过预算了，需要减少部分红包金额
	if leftMoney < 0 {
		for {
			found := 0
			for index, value := range data {
				//减少循环优化
				if leftMoney >= 0 {
					break
				}

				//预判
				afterLeftMoney := leftMoney + hb.PrecisionMinVal
				afterVal := value - hb.PrecisionMinVal
				if afterLeftMoney <= 0 && afterVal >= hb.RangeStart {
					found = 1
					data[index] = Round(afterVal, hb.Precision)
					leftMoney = afterLeftMoney
					////精度
					leftMoney = Round(leftMoney, hb.Precision)
				}
			}

			//如果一个减少的红包都没有的话，需要结束，否则死循环
			if found == 0 {
				break;
			}

			if leftMoney >= 0 {
				break
			}
		}
	}

	return leftMoney, data
}

// 洗牌算法（数组打乱排序）
func shuffle(arr []float64) []float64 {
	rand.Seed(time.Now().UnixNano())
	var i, j int
	var temp float64
	for i = len(arr) - 1; i > 0; i-- {
		j = rand.Intn(i + 1)
		temp = arr[i]
		arr[i] = arr[j]
		arr[j] = temp
	}
	return arr
}
