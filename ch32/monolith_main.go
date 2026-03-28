package main

// MonolithMain shows the original monolithic architecture.
func MonolithMain() {
	db := initDB()
	redis := initRedis()
	mq := initMQ()
	_, _, _ = db, redis, mq
}

func initDB() interface{}    { return nil }
func initRedis() interface{} { return nil }
func initMQ() interface{}   { return nil }
