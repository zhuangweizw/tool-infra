package test

import (
	"context"
	"fmt"
	. "github.com/smartystreets/goconvey/convey"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"gopkg.in/mgo.v2/bson"
	"testing"
	"time"
)

type Worth struct {
	Id          bson.ObjectId `bson:"_id"`
	FundCode    string        `bson:"fund_code"`
	FundName    string        `bson:"fund_name"`
	UnitWorth   string        `bson:"unit_worth"`
	AddWorth    string        `bson:"add_worth"`
	DayAddWorth string        `bson:"day_add_worth"`
	DayAddRate  string        `bson:"day_add_rate"`
	TradeDate   string        `bson:"trade_date"`
}

func TestMongoDB(t *testing.T) {
	Convey("测试MongoDB", t, func() {
		ctx, _ := context.WithTimeout(context.Background(), 10*time.Second)
		uri := fmt.Sprintf("mongodb://%+v:%+v@%+v:%+v/%+v",
			"fundRoot", "2021suzxinqupinoXQ", "106.14.121.160", "27017", "fund")
		client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
		collection := client.Database("fund").Collection("fund_worth")

		ctx, _ = context.WithTimeout(context.Background(), 30*time.Second)
		cur, err := collection.Find(ctx, bson.M{"fund_code": "013763", "trade_date": "2022-02-25"})
		if err != nil {
			fmt.Println(err.Error())
		}
		defer cur.Close(ctx)
		for cur.Next(ctx) {
			var result Worth
			err := cur.Decode(&result)
			if err != nil {
				fmt.Println(err.Error())
			}
			fmt.Printf("%s\n", result)
		}
		if err := cur.Err(); err != nil {
			fmt.Println(err.Error())
		}
	})
}


func TestUtil(t *testing.T) {
	fmt.Println(int64(time.Hour*2/1e9))
}