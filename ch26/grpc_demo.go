package ch26

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"
)

// ============================================================
// gRPC 服务端实现
// 注意：以下代码依赖 protoc 生成的 pb 包，这里用注释标注导入
// import pb "your-module/user"
// import "google.golang.org/grpc"
// ============================================================

// UserServiceServer 实现 gRPC 服务接口（伪代码，依赖生成的 pb 包）
// type UserServiceServer struct {
//     pb.UnimplementedUserServiceServer // 嵌入默认实现，向前兼容
// }
//
// func (s *UserServiceServer) GetUser(ctx context.Context,
//     req *pb.UserRequest) (*pb.UserResponse, error) {
//     return &pb.UserResponse{
//         UserId:   req.UserId,
//         Username: "zhangsan",
//         Email:    "zhangsan@example.com",
//         Age:      28,
//     }, nil
// }
//
// func main() {
//     lis, err := net.Listen("tcp", ":50051")
//     if err != nil { log.Fatal(err) }
//     s := grpc.NewServer()
//     pb.RegisterUserServiceServer(s, &UserServiceServer{})
//     fmt.Println("gRPC 服务启动，监听 :50051")
//     s.Serve(lis)
// }

// ============================================================
// gRPC 客户端（伪代码）
// ============================================================

// func main() {
//     conn, err := grpc.Dial("localhost:50051",
//         grpc.WithTransportCredentials(insecure.NewCredentials()))
//     if err != nil { log.Fatal(err) }
//     defer conn.Close()
//
//     client := pb.NewUserServiceClient(conn)
//     resp, err := client.GetUser(context.Background(),
//         &pb.UserRequest{UserId: 12345})
//     if err != nil { log.Fatal(err) }
//     fmt.Printf("用户: %s, 邮箱: %s, 年龄: %d\n",
//         resp.Username, resp.Email, resp.Age)
// }

// ============================================================
// gRPC 四种通信模式
// ============================================================

// OrderServiceServerStreaming 服务端流：持续推送订单状态变更
// proto 定义: rpc WatchOrder (OrderRequest) returns (stream OrderUpdate);
// func (s *OrderServiceServer) WatchOrder(req *pb.OrderRequest,
//     stream pb.OrderService_WatchOrderServer) error {
//     for {
//         update := pollOrderUpdate(req.OrderId)
//         if update != nil {
//             if err := stream.Send(update); err != nil {
//                 return err // 客户端断开连接
//             }
//         }
//         time.Sleep(2 * time.Second)
//     }
// }
func pollOrderUpdate(orderID string) interface{} {
	_ = orderID
	return nil
}

// UploadServiceClientStreaming 客户端流：接收所有分片后返回结果
// proto 定义: rpc UploadFile (stream FileChunk) returns (UploadResult);
// func (s *UploadServiceServer) UploadFile(
//     stream pb.UploadService_UploadFileServer) error {
//     var totalSize int64
//     for {
//         chunk, err := stream.Recv()
//         if err == io.EOF {
//             return stream.SendAndClose(&pb.UploadResult{
//                 FileId: "file_001", FileSize: totalSize,
//             })
//         }
//         if err != nil { return err }
//         totalSize += int64(len(chunk.Data))
//     }
// }

// ChatServiceBidirectional 双向流：同时读写
// proto 定义: rpc Chat (stream ChatMessage) returns (stream ChatMessage);
// func (s *ChatServiceServer) Chat(
//     stream pb.ChatService_ChatServer) error {
//     for {
//         msg, err := stream.Recv()
//         if err == io.EOF { return nil }
//         if err != nil { return err }
//         reply := &pb.ChatMessage{
//             Content: "收到: " + msg.Content, SenderId: "server",
//         }
//         if err := stream.Send(reply); err != nil { return err }
//     }
// }

// gRPC 连接管理示例（伪代码）
func GrpcConnectionManagement() {
	// 错误示范：每次请求都 Dial + 没有超时
	// conn, _ := grpc.Dial("localhost:50051", ...)
	// defer conn.Close() // 用完就关，浪费连接！

	// 正确：全局复用连接 + context 控制超时
	// var userConn *grpc.ClientConn
	// func init() {
	//     userConn, _ = grpc.Dial("localhost:50051",
	//         grpc.WithTransportCredentials(insecure.NewCredentials()))
	// }
	// func getUser(id int64) (*pb.UserResponse, error) {
	//     ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	//     defer cancel()
	//     return pb.NewUserServiceClient(userConn).GetUser(ctx, &pb.UserRequest{UserId: id})
	// }

	// 拦截器（中间件）
	// loggingInterceptor := func(ctx context.Context, req interface{},
	//     info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	//     start := time.Now()
	//     resp, err := handler(ctx, req)
	//     log.Printf("[%s] 耗时 %v, 错误 %v", info.FullMethod, time.Since(start), err)
	//     return resp, err
	// }
	// s := grpc.NewServer(grpc.UnaryInterceptor(loggingInterceptor))
}

// 占位使用导入
var _ = fmt.Sprintf
var _ = log.Printf
var _ = io.EOF
var _ = time.Second
var _ = context.Background
