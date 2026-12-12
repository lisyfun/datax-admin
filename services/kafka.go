package services

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"datax-admin/config"
	"datax-admin/models"
	"datax-admin/utils/logger"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl"
	"github.com/segmentio/kafka-go/sasl/plain"
	"github.com/segmentio/kafka-go/sasl/scram"
)

var (
	kafkaCAsOnce sync.Once
	kafkaCAs     *x509.CertPool
)

// newKafkaTLSConfig 构建 Kafka 客户端 TLS 配置。
// 默认校验 broker 证书与主机名；仅当安全设置中开启「跳过 TLS 证书校验」时跳过，
// 也可通过配置文件 kafka.ca_file 指定自签 CA。
func newKafkaTLSConfig() *tls.Config {
	security := GetSecuritySettingsService().Get()
	cfg := &tls.Config{
		MinVersion: tls.VersionTLS12,
		// 由「系统管理 → 安全设置」动态控制，默认 false（校验证书与主机名）
		InsecureSkipVerify: security.KafkaInsecureSkipVerify, // #nosec G402 -- 配置项控制，默认安全
	}
	if pool := kafkaRootCAs(); pool != nil {
		cfg.RootCAs = pool
	}
	return cfg
}

// kafkaRootCAs 懒加载并缓存 kafka.ca_file 指定的 CA 证书。
func kafkaRootCAs() *x509.CertPool {
	kafkaCAsOnce.Do(func() {
		path := config.GlobalConfig.Kafka.CAFile
		if path == "" {
			return
		}
		// #nosec G304 -- 路径来自运维配置项 kafka.ca_file，不接受外部请求输入
		pem, err := os.ReadFile(path)
		if err != nil {
			logger.Error("读取 Kafka CA 证书失败: %v", err)
			return
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			logger.Error("解析 Kafka CA 证书失败: %s", path)
			return
		}
		kafkaCAs = pool
	})
	return kafkaCAs
}

// applyKafkaSecurity 按安全协议配置 Kafka dialer 的 TLS 与 SASL。
// 支持 PLAINTEXT / SASL_PLAINTEXT / SSL / SASL_SSL；未知协议直接报错，避免静默降级为明文。
func applyKafkaSecurity(dialer *kafka.Dialer, cluster *models.KafkaCluster) error {
	protocol := strings.ToUpper(strings.TrimSpace(cluster.SecurityProtocol))
	switch protocol {
	case "", "PLAINTEXT":
		// 明文连接
	case "SSL":
		// 仅 TLS（不启用 SASL）
		dialer.TLS = newKafkaTLSConfig()
	case "SASL_PLAINTEXT", "SASL_SSL":
		mechanism, err := newKafkaSASLMechanism(cluster)
		if err != nil {
			return err
		}
		dialer.SASLMechanism = mechanism
		if protocol == "SASL_SSL" {
			dialer.TLS = newKafkaTLSConfig()
		}
	default:
		return fmt.Errorf("不支持的 Kafka 安全协议: %s（支持 PLAINTEXT/SASL_PLAINTEXT/SSL/SASL_SSL）", cluster.SecurityProtocol)
	}
	return nil
}

// newKafkaSASLMechanism 构建并校验 SASL 机制。默认 PLAIN。
func newKafkaSASLMechanism(cluster *models.KafkaCluster) (sasl.Mechanism, error) {
	mechanism := strings.ToUpper(strings.TrimSpace(cluster.SaslMechanism))
	switch mechanism {
	case "", "PLAIN":
		return plain.Mechanism{Username: cluster.Username, Password: cluster.Password}, nil
	case "SCRAM-SHA-256":
		return scram.Mechanism(scram.SHA256, cluster.Username, cluster.Password)
	case "SCRAM-SHA-512":
		return scram.Mechanism(scram.SHA512, cluster.Username, cluster.Password)
	default:
		return nil, fmt.Errorf("不支持的 Kafka SASL 机制: %s（支持 PLAIN/SCRAM-SHA-256/SCRAM-SHA-512）", cluster.SaslMechanism)
	}
}

// KafkaService 提供 Kafka 集群管理相关的服务
type KafkaService struct {
	healthMu       sync.Mutex
	healthStopChan chan struct{}
}

// NewKafkaService 创建 KafkaService 实例
func NewKafkaService() *KafkaService {
	return &KafkaService{}
}

// StopHealthCheck 停止集群健康检查后台任务（幂等）
func (s *KafkaService) StopHealthCheck() {
	if s == nil {
		return
	}
	s.healthMu.Lock()
	defer s.healthMu.Unlock()
	if s.healthStopChan != nil {
		close(s.healthStopChan)
		s.healthStopChan = nil
	}
}

// getClusterByID 仅从数据库查询集群元数据，不触发外部健康检查或全量分区读取。
func (s *KafkaService) getClusterByID(id uint) (*models.KafkaCluster, error) {
	var cluster models.KafkaCluster
	if err := models.DB.First(&cluster, id).Error; err != nil {
		return nil, err
	}
	return &cluster, nil
}

// KafkaClusterListResponse 集群列表响应
type KafkaClusterListResponse struct {
	Total int64                 `json:"total"`
	Items []models.KafkaCluster `json:"items"`
}

// KafkaTopicListResponse Topic列表响应
type KafkaTopicListResponse struct {
	Total int64        `json:"total"`
	Items []KafkaTopic `json:"items"`
}

// KafkaTopic Topic信息
type KafkaTopic struct {
	Name        string `json:"name"`
	Partitions  int    `json:"partitions"`
	Replicas    int    `json:"replicas"`
	AvgLogSize  string `json:"avgLogSize"`
	LogSize     string `json:"logSize"`
	ClusterID   uint   `json:"clusterId"`
	ClusterName string `json:"clusterName"`
}

// KafkaMessage 消息信息
type KafkaMessage struct {
	Partition int       `json:"partition"`
	Key       string    `json:"key"`
	Offset    int64     `json:"offset"`
	Timestamp time.Time `json:"timestamp"`
	MsgType   string    `json:"msgType"`
	MsgData   string    `json:"msgData"`
	Value     string    `json:"value"`
}

// TopicMetadata 主题元数据
type TopicMetadata struct {
	Topic      string
	Partitions []kafka.Partition
}

// TopicConfig 主题配置
type TopicConfig struct {
	Topic             string
	NumPartitions     int32
	ReplicationFactor int16
}

// ValidateClusterConnection 验证集群连接
func (s *KafkaService) ValidateClusterConnection(cluster *models.KafkaCluster) error {
	// 使用 kafka-go 验证连接
	conn, err := s.getKafkaConn(cluster)
	if err != nil {
		return fmt.Errorf("连接失败: %v", err)
	}
	defer conn.Close()

	// 尝试获取 broker 控制器来验证连接
	_, err = conn.Controller()
	if err != nil {
		return fmt.Errorf("验证失败: %v", err)
	}

	return nil
}

// CreateKafkaCluster 创建 Kafka 集群
func (s *KafkaService) CreateKafkaCluster(cluster *models.KafkaCluster) error {
	// 先验证连接
	if err := s.ValidateClusterConnection(cluster); err != nil {
		return err
	}

	// 如果未设置，给 last_check_time 赋当前时间
	if cluster.LastCheckTime.IsZero() {
		cluster.LastCheckTime = time.Now()
	}

	// 验证成功后创建集群
	return models.DB.Create(cluster).Error
}

// UpdateKafkaCluster 更新 Kafka 集群
func (s *KafkaService) UpdateKafkaCluster(cluster *models.KafkaCluster) error {
	// 先验证连接
	if err := s.ValidateClusterConnection(cluster); err != nil {
		return err
	}

	// 创建数据库操作的超时上下文
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 验证成功后更新集群，使用 Select 指定要更新的字段，避免全表更新
	return models.DB.WithContext(ctx).Model(cluster).Select(
		"name", "broker_servers", "delay_message", "security_protocol",
		"sasl_mechanism", "username", "password", "description", "status",
	).Updates(cluster).Error
}

// DeleteKafkaCluster 删除 Kafka 集群
func (s *KafkaService) DeleteKafkaCluster(id uint) error {
	return models.DB.Delete(&models.KafkaCluster{}, id).Error
}

// GetKafkaCluster 获取 Kafka 集群详情
func (s *KafkaService) GetKafkaCluster(id uint) (*models.KafkaCluster, error) {
	var cluster models.KafkaCluster
	if err := models.DB.First(&cluster, id).Error; err != nil {
		return nil, err
	}

	// 检查集群状态
	if err := s.CheckClusterStatus(&cluster); err != nil {
		// 减少日志输出
		return &cluster, nil
	}

	// 如果集群不可用，直接返回
	if !cluster.Status {
		return &cluster, nil
	}

	// 连接到 Kafka 集群
	conn, err := s.getKafkaConn(&cluster)
	if err != nil {
		// 减少日志输出
		return &cluster, nil
	}
	defer conn.Close()

	// 获取 Topic 数量
	topics, err := conn.ReadPartitions()
	if err == nil {
		// 统计唯一的 topic 名称
		topicMap := make(map[string]bool)
		for _, p := range topics {
			//如果topic名称包含"__consumer_offsets"，则不统计
			if strings.Contains(p.Topic, "__consumer_offsets") {
				continue
			}
			topicMap[p.Topic] = true
		}
		cluster.TopicCount = len(topicMap)
	}

	// 获取消费者组数量
	// 由于 kafka-go 没有直接获取消费者组的 API，我们设置一个默认值
	cluster.ConsumerGroupCount = 1

	return &cluster, nil
}

// ListKafkaClusters 获取 Kafka 集群列表
func (s *KafkaService) ListKafkaClusters(page, pageSize int, search string) (*KafkaClusterListResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	} else if pageSize > 100 {
		pageSize = 100
	}

	var clusters []models.KafkaCluster
	var total int64

	query := models.DB.Model(&models.KafkaCluster{})

	if search != "" {
		query = query.Where("name LIKE ?", "%"+search+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	// 直接获取集群信息
	if err := query.Offset((page - 1) * pageSize).Limit(pageSize).Find(&clusters).Error; err != nil {
		return nil, err
	}

	type clusterProbeResult struct {
		status     bool
		topicCount int
	}

	// 使用wg并发获取每个集群的详细信息
	var wg sync.WaitGroup
	// 限制并发请求数量
	semaphore := make(chan struct{}, 3)

	for i := range clusters {
		wg.Add(1)
		semaphore <- struct{}{} // 获取信号量

		go func(index int) {
			defer func() {
				<-semaphore // 释放信号量
				wg.Done()
			}()

			// 计算 Broker 数量
			clusters[index].BrokerCount = len(strings.Split(clusters[index].BrokerServers, ","))

			// 为避免影响列表页面加载速度，设置较短的超时时间，并通过只读副本与带缓冲通道消除超时后的数据竞争
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()

			snapshot := clusters[index]
			resCh := make(chan clusterProbeResult, 1)

			go func() {
				res := clusterProbeResult{
					status:     false,
					topicCount: snapshot.TopicCount,
				}

				conn, err := s.getKafkaConnCtx(ctx, &snapshot)
				if err != nil {
					resCh <- res
					return
				}
				defer conn.Close()

				if dl, ok := ctx.Deadline(); ok {
					_ = conn.SetDeadline(dl)
				}

				// 尝试获取主题数量
				topics, err := conn.ReadPartitions()
				if err == nil {
					topicMap := make(map[string]bool)
					for _, p := range topics {
						if p.Topic == "__consumer_offsets" {
							continue
						}
						topicMap[p.Topic] = true
					}
					res.topicCount = len(topicMap)
				}

				// 查询数据库获取主题数量作为备选，排除 __consumer_offsets
				var topicCount int64
				if err := models.DB.WithContext(ctx).Model(&models.KafkaTopic{}).
					Where("cluster_id = ? AND name != ?", snapshot.ID, "__consumer_offsets").
					Count(&topicCount).Error; err == nil && topicCount > 0 &&
					(res.topicCount == 0 || topicCount > int64(res.topicCount)) {
					res.topicCount = int(topicCount)
				}

				res.status = true
				resCh <- res
			}()

			// 等待完成或超时（只有外层 goroutine 在 wg.Done() 前写入 clusters[index]）
			select {
			case res := <-resCh:
				clusters[index].Status = res.status
				clusters[index].TopicCount = res.topicCount
			case <-ctx.Done():
				logger.Info("获取集群 [%s] 详情超时", snapshot.Name)
			}
		}(i)
	}

	// 等待所有goroutine完成
	wg.Wait()

	return &KafkaClusterListResponse{
		Total: total,
		Items: clusters,
	}, nil
}

// CheckClusterStatus 检查集群状态
func (s *KafkaService) CheckClusterStatus(cluster *models.KafkaCluster) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.checkClusterStatusCtx(ctx, cluster)
}

func (s *KafkaService) checkClusterStatusCtx(ctx context.Context, cluster *models.KafkaCluster) error {
	now := time.Now()
	cluster.LastCheckTime = now

	conn, err := s.getKafkaConnCtx(ctx, cluster)
	if err != nil {
		cluster.Status = false
		return models.DB.WithContext(ctx).Model(cluster).Updates(map[string]interface{}{
			"status":          false,
			"last_check_time": now,
		}).Error
	}
	defer conn.Close()

	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	}

	if _, err = conn.Controller(); err != nil {
		cluster.Status = false
		return models.DB.WithContext(ctx).Model(cluster).Updates(map[string]interface{}{
			"status":          false,
			"last_check_time": now,
		}).Error
	}

	cluster.Status = true
	return models.DB.WithContext(ctx).Model(cluster).Updates(map[string]interface{}{
		"status":          true,
		"last_check_time": now,
	}).Error
}

// StartClusterHealthCheck 启动集群健康检查
func (s *KafkaService) StartClusterHealthCheck(checkInterval time.Duration) {
	// 增加检查间隔，减少频繁连接
	if checkInterval < 10*time.Minute {
		checkInterval = 10 * time.Minute // 将最小间隔增加到10分钟
	}

	s.healthMu.Lock()
	if s.healthStopChan != nil {
		close(s.healthStopChan)
	}
	stopCh := make(chan struct{})
	s.healthStopChan = stopCh
	s.healthMu.Unlock()

	logger.Info("Kafka集群健康检查已启动，检查间隔: %v", checkInterval)

	go func() {
		ticker := time.NewTicker(checkInterval)
		defer ticker.Stop()
		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				var clusters []models.KafkaCluster
				if err := models.DB.Find(&clusters).Error; err != nil {
					logger.Info("获取Kafka集群列表失败: %v", err)
					continue
				}

				semaphore := make(chan struct{}, 2) // 最多2个并发检查
				var wg sync.WaitGroup

				for _, cluster := range clusters {
					select {
					case <-stopCh:
						wg.Wait()
						return
					case semaphore <- struct{}{}:
					}
					clusterCopy := cluster
					wg.Add(1)
					go func() {
						defer func() {
							<-semaphore
							wg.Done()
						}()

						ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
						defer cancel()
						if err := s.checkClusterStatusCtx(ctx, &clusterCopy); err != nil {
							logger.Info("检查Kafka集群 [%s] 状态失败: %v", clusterCopy.Name, err)
						}
					}()
				}
				wg.Wait()
			}
		}
	}()
}

// getKafkaConn 获取 Kafka 连接
func (s *KafkaService) getKafkaConn(cluster *models.KafkaCluster) (*kafka.Conn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return s.getKafkaConnCtx(ctx, cluster)
}

func (s *KafkaService) getKafkaConnCtx(ctx context.Context, cluster *models.KafkaCluster) (*kafka.Conn, error) {
	// 解析 broker 地址
	brokers := strings.Split(cluster.BrokerServers, ",")
	if len(brokers) == 0 || strings.TrimSpace(brokers[0]) == "" {
		return nil, fmt.Errorf("未配置 Kafka broker 地址")
	}

	// 使用第一个 broker 建立连接
	broker := strings.TrimSpace(brokers[0])

	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
	}

	// 创建 TCP 连接
	dialer := &kafka.Dialer{
		Timeout:   2 * time.Second, // 减少连接超时
		DualStack: false,           // 禁用 IPv6
	}

	// 添加认证与 TLS 配置
	if err := applyKafkaSecurity(dialer, cluster); err != nil {
		return nil, err
	}

	// 创建连接
	conn, err := dialer.DialContext(ctx, "tcp", broker)
	if err != nil {
		return nil, fmt.Errorf("连接 Kafka 失败: %v", err)
	}

	return conn, nil
}

// ListTopics 获取 Topic 列表
func (s *KafkaService) ListTopics(clusterID uint, page, pageSize int, search string) (*KafkaTopicListResponse, error) {
	// 创建主题服务实例
	topicService := NewKafkaTopicService(s)

	// 直接使用 GetTopics 方法从数据库获取主题列表
	return topicService.GetTopics(clusterID, page, pageSize, search)
}

// ConsumeMessages 消费消息
func (s *KafkaService) ConsumeMessages(clusterID uint, topic string, partition int, offset int64, count int, keyFilter, valueFilter string) ([]KafkaMessage, error) {
	if partition < 0 || partition > math.MaxInt32 {
		return nil, fmt.Errorf("分区号超出范围: %d", partition)
	}
	if count < 1 {
		count = 10
	} else if count > 100 {
		count = 100
	}

	// 仅读取集群配置，避免额外触发健康检查和全量分区拉取
	cluster, err := s.getClusterByID(clusterID)
	if err != nil {
		return nil, err
	}

	// 记录请求参数
	logger.Info("Kafka消费请求 - 集群: %d, 主题: %s, 分区: %d, 偏移量: %d, 数量: %d",
		clusterID, topic, partition, offset, count)

	// 获取分区最早和最新偏移量，用于校验
	offsetCtx, offsetCancel := context.WithTimeout(context.Background(), 5*time.Second)
	earliestOffset, latestOffset, err := s.getPartitionOffsetsWithCluster(offsetCtx, cluster, topic, int32(partition))
	offsetCancel()
	if err != nil {
		logger.Info("获取分区偏移量范围失败: %v", err)
	} else {
		logger.Info("分区偏移量范围 - 最早: %d, 最新: %d", earliestOffset, latestOffset)

		// 如果请求的偏移量小于最早可用偏移量，则使用最早偏移量
		if offset < earliestOffset {
			logger.Info("请求的偏移量(%d)小于最早可用偏移量(%d)，将使用最早偏移量", offset, earliestOffset)
			offset = earliestOffset
		}

		// 如果请求的偏移量大于或等于最新偏移量，并且偏移量非零，则调整为能够读取到消息的偏移量
		if offset >= latestOffset && latestOffset > 0 {
			adjustedOffset := latestOffset - int64(count)
			if adjustedOffset < earliestOffset {
				adjustedOffset = earliestOffset
			}
			logger.Info("请求的偏移量(%d)大于或等于最新偏移量(%d)，调整为偏移量(%d)以获取最近的消息",
				offset, latestOffset, adjustedOffset)
			offset = adjustedOffset
		}
	}

	// 创建 Kafka 读取器
	brokers := strings.Split(cluster.BrokerServers, ",")
	logger.Info("连接Kafka brokers: %v", brokers)

	// 创建 dialer
	dialer := &kafka.Dialer{
		Timeout:   3 * time.Second,
		DualStack: false,
	}

	// 添加认证与 TLS 配置
	if err := applyKafkaSecurity(dialer, cluster); err != nil {
		return nil, err
	}

	// 创建读取器，确保使用指定的起始偏移量
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     brokers,
		Topic:       topic,
		Partition:   partition,
		Dialer:      dialer,
		MinBytes:    1,
		MaxBytes:    10e6,
		MaxWait:     200 * time.Millisecond,
		StartOffset: offset,
	})
	defer reader.Close()

	// 设置读取器的偏移量
	if err = reader.SetOffset(offset); err != nil {
		return nil, fmt.Errorf("设置读取器偏移量失败: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	messages, err := consumeFromReader(ctx, reader, offset, count, keyFilter, valueFilter, time.Second, 2*time.Second)
	if err != nil {
		return nil, err
	}

	if len(messages) > 0 {
		firstOffset := messages[0].Offset
		lastOffset := messages[len(messages)-1].Offset
		logger.Info("返回消息偏移量范围: %d - %d, 总条数: %d", firstOffset, lastOffset, len(messages))
	}

	return messages, nil
}

type kafkaMessageReader interface {
	ReadMessage(ctx context.Context) (kafka.Message, error)
}

// consumeFromReader 从 reader 中读取并过滤消息，确保无 goroutine 泄漏、无 timer 数据竞争且在读取完成时立即退出。
func consumeFromReader(
	parent context.Context,
	reader kafkaMessageReader,
	startOffset int64,
	count int,
	keyFilter, valueFilter string,
	idleTimeout, perMsgTimeout time.Duration,
) ([]KafkaMessage, error) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	maxScan := count
	if keyFilter != "" || valueFilter != "" {
		maxScan = count * 10
		if maxScan > 1000 {
			maxScan = 1000
		}
	}

	messageChan := make(chan kafka.Message, 1)
	errorChan := make(chan error, 1)
	readerDone := make(chan struct{})

	go func() {
		defer close(readerDone)
		defer close(messageChan)

		startTime := time.Now()
		for i := 0; i < maxScan; i++ {
			msgCtx, msgCancel := context.WithTimeout(ctx, perMsgTimeout)
			msg, err := reader.ReadMessage(msgCtx)
			msgCancel()

			if err != nil {
				if !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
					logger.Info("读取Kafka消息失败: %v", err)
					select {
					case errorChan <- err:
					case <-ctx.Done():
					}
				} else {
					logger.Info("读取Kafka消息超时，已读取 %d 条消息", i)
				}
				return
			}

			if i == 0 {
				logger.Info("首条消息的偏移量: %d (与请求偏移量相差: %d)", msg.Offset, msg.Offset-startOffset)
			}

			select {
			case messageChan <- msg:
			case <-ctx.Done():
				return
			}
		}

		logger.Info("Kafka消息读取完成，耗时: %v", time.Since(startTime))
	}()

	// 确保返回前取消并等待读 goroutine 退出，防止调用方 defer reader.Close() 与 ReadMessage 竞态或 goroutine 泄漏
	defer func() {
		cancel()
		<-readerDone
	}()

	// noMessageTimer 仅由主 goroutine 独占访问与 Reset，彻底消除跨 goroutine 竞态
	noMessageTimer := time.NewTimer(idleTimeout)
	defer noMessageTimer.Stop()

	resetIdleTimer := func() {
		if !noMessageTimer.Stop() {
			select {
			case <-noMessageTimer.C:
			default:
			}
		}
		noMessageTimer.Reset(idleTimeout)
	}

	messages := make([]KafkaMessage, 0, count)

	for len(messages) < count {
		select {
		case msg, ok := <-messageChan:
			if !ok {
				// 读取 goroutine 已正常结束，检查是否有错误再立即返回
				select {
				case err := <-errorChan:
					if len(messages) > 0 {
						logger.Info("遇到错误但已读取 %d 条消息，返回已读取消息: %v", len(messages), err)
						return messages, nil
					}
					return nil, err
				default:
					return messages, nil
				}
			}

			resetIdleTimer()

			if keyFilter != "" && !strings.Contains(string(msg.Key), keyFilter) {
				continue
			}
			if valueFilter != "" && !strings.Contains(string(msg.Value), valueFilter) {
				continue
			}

			message := KafkaMessage{
				Partition: msg.Partition,
				Key:       string(msg.Key),
				Offset:    msg.Offset,
				Timestamp: msg.Time,
				Value:     string(msg.Value),
			}

			var jsonData map[string]any
			if err := json.Unmarshal(msg.Value, &jsonData); err == nil {
				if msgType, ok := jsonData["msgType"].(string); ok {
					message.MsgType = msgType
				}
				if msgData, ok := jsonData["msgData"]; ok {
					msgDataBytes, _ := json.Marshal(msgData)
					message.MsgData = string(msgDataBytes)
				}
			}

			messages = append(messages, message)

		case err := <-errorChan:
			if len(messages) > 0 {
				logger.Info("遇到错误但已读取 %d 条消息，返回已读取消息: %v", len(messages), err)
				return messages, nil
			}
			return nil, err

		case <-noMessageTimer.C:
			if len(messages) > 0 {
				logger.Info("一段时间内没有新消息，提前返回 %d 条消息", len(messages))
				return messages, nil
			}
			logger.Info("未找到符合条件的消息")
			return []KafkaMessage{}, nil

		case <-ctx.Done():
			if len(messages) > 0 {
				logger.Info("请求超时，返回已读取的 %d 条消息", len(messages))
				return messages, nil
			}
			logger.Info("请求超时，未读取到任何消息")
			return []KafkaMessage{}, nil
		}
	}

	return messages, nil
}

// CreateTopic 创建 Topic
func (s *KafkaService) CreateTopic(clusterID uint, name string, partitions, replicas int) error {
	cluster, err := s.getClusterByID(clusterID)
	if err != nil {
		return err
	}

	conn, err := s.getKafkaConn(cluster)
	if err != nil {
		return err
	}
	defer conn.Close()

	return conn.CreateTopics(kafka.TopicConfig{
		Topic:             name,
		NumPartitions:     partitions,
		ReplicationFactor: replicas,
	})
}

// DeleteTopic 删除 Topic
func (s *KafkaService) DeleteTopic(clusterID uint, name string) error {
	cluster, err := s.getClusterByID(clusterID)
	if err != nil {
		return err
	}

	conn, err := s.getKafkaConn(cluster)
	if err != nil {
		return err
	}
	defer conn.Close()

	return conn.DeleteTopics(name)
}

// AlterTopic 修改 Topic
func (s *KafkaService) AlterTopic(clusterID uint, name string, partitions int) error {
	// 由于 kafka-go 不支持在线扩容分区，直接返回明确错误，避免无效网络连接
	return fmt.Errorf("修改分区功能在 kafka-go 中不直接支持")
}

// GetTopicDetails 获取 Topic 详情
func (s *KafkaService) GetTopicDetails(clusterID uint, name string) (*KafkaTopic, error) {
	cluster, err := s.getClusterByID(clusterID)
	if err != nil {
		return nil, err
	}

	conn, err := s.getKafkaConn(cluster)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	partitions, err := conn.ReadPartitions(name)
	if err != nil {
		return nil, err
	}

	if len(partitions) == 0 {
		return nil, fmt.Errorf("topic %s not found", name)
	}

	replicas := len(partitions[0].Replicas)

	// 在带超时的上下文中直接获取日志大小，避免无同步共享变量写竞态
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var logSize int64
	var avgLogSize int64
	if _, _, size, infoErr := s.getTopicInfoWithCluster(ctx, cluster, name); infoErr == nil && size > 0 {
		logSize = size
		if len(partitions) > 0 {
			avgLogSize = logSize / int64(len(partitions))
		}
	}

	topic := &KafkaTopic{
		Name:        name,
		Partitions:  len(partitions),
		Replicas:    replicas,
		AvgLogSize:  formatBytes(avgLogSize),
		LogSize:     formatBytes(logSize),
		ClusterID:   cluster.ID,
		ClusterName: cluster.Name,
	}

	return topic, nil
}

// GetTopicPartitions 获取 Topic 分区信息
func (s *KafkaService) GetTopicPartitions(clusterID uint, name string) ([]int32, error) {
	cluster, err := s.getClusterByID(clusterID)
	if err != nil {
		return nil, err
	}

	conn, err := s.getKafkaConn(cluster)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	partitions, err := conn.ReadPartitions(name)
	if err != nil {
		return nil, err
	}

	if len(partitions) == 0 {
		return nil, fmt.Errorf("topic %s not found", name)
	}

	result := make([]int32, len(partitions))
	for i, p := range partitions {
		if p.ID < 0 || p.ID > math.MaxInt32 {
			return nil, fmt.Errorf("分区号超出范围: %d", p.ID)
		}
		result[i] = int32(p.ID)
	}

	return result, nil
}

// GetPartitionOffsets 获取分区偏移量
func (s *KafkaService) GetPartitionOffsets(clusterID uint, topicName string, partition int32) (int64, int64, error) {
	cluster, err := s.getClusterByID(clusterID)
	if err != nil {
		return 0, 0, fmt.Errorf("获取集群信息失败: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.getPartitionOffsetsWithCluster(ctx, cluster, topicName, partition)
}

func (s *KafkaService) getPartitionOffsetsWithCluster(ctx context.Context, cluster *models.KafkaCluster, topicName string, partition int32) (int64, int64, error) {
	brokers := strings.Split(cluster.BrokerServers, ",")
	if len(brokers) == 0 || strings.TrimSpace(brokers[0]) == "" {
		return 0, 0, fmt.Errorf("未配置 Kafka broker 地址")
	}

	brokerAddr := strings.TrimSpace(brokers[0])
	if !strings.Contains(brokerAddr, ":") {
		return 0, 0, fmt.Errorf("broker地址格式错误，应为host:port格式")
	}

	dialer := &kafka.Dialer{
		Timeout:   3 * time.Second,
		DualStack: false,
	}

	if err := applyKafkaSecurity(dialer, cluster); err != nil {
		return 0, 0, err
	}

	partitionInfo, err := dialer.LookupPartition(ctx, "tcp", brokerAddr, topicName, int(partition))
	if err != nil {
		return 0, 0, fmt.Errorf("查找分区信息失败: %v", err)
	}

	conn, err := dialer.DialPartition(ctx, "tcp", brokerAddr, partitionInfo)
	if err != nil {
		return 0, 0, fmt.Errorf("连接分区失败: %v", err)
	}
	defer conn.Close()

	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	}

	oldest, err := conn.ReadFirstOffset()
	if err != nil {
		return 0, 0, fmt.Errorf("获取最早偏移量失败: %v", err)
	}

	newest, err := conn.ReadLastOffset()
	if err != nil {
		return 0, 0, fmt.Errorf("获取最新偏移量失败: %v", err)
	}

	return oldest, newest, nil
}

// GetTopicInfo 获取主题信息（起始偏移量、结束偏移量、消息数量）
func (s *KafkaService) GetTopicInfo(clusterID uint, topicName string) (int64, int64, int64, error) {
	cluster, err := s.getClusterByID(clusterID)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("获取集群信息失败: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	return s.getTopicInfoWithCluster(ctx, cluster, topicName)
}

func (s *KafkaService) getTopicInfoWithCluster(ctx context.Context, cluster *models.KafkaCluster, topicName string) (int64, int64, int64, error) {
	brokers := strings.Split(cluster.BrokerServers, ",")
	if len(brokers) == 0 || strings.TrimSpace(brokers[0]) == "" {
		return 0, 0, 0, fmt.Errorf("未配置 Kafka broker 地址")
	}

	brokerAddr := strings.TrimSpace(brokers[0])
	if !strings.Contains(brokerAddr, ":") {
		return 0, 0, 0, fmt.Errorf("broker地址格式错误，应为host:port格式")
	}

	dialer := &kafka.Dialer{
		Timeout:   1 * time.Second,
		DualStack: false,
	}

	if err := applyKafkaSecurity(dialer, cluster); err != nil {
		return 0, 0, 0, err
	}

	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
	}

	partitions, err := dialer.LookupPartitions(ctx, "tcp", brokerAddr, topicName)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("查找分区信息失败: %v", err)
	}

	maxPartitions := 5
	if len(partitions) > maxPartitions {
		partitions = partitions[:maxPartitions]
	}

	type partitionResult struct {
		oldest int64
		newest int64
	}
	resultChan := make(chan partitionResult, len(partitions))

	var wg sync.WaitGroup
	for _, p := range partitions {
		wg.Add(1)
		go func(p kafka.Partition) {
			defer wg.Done()

			connCtx, connCancel := context.WithTimeout(ctx, 1*time.Second)
			defer connCancel()

			conn, err := dialer.DialPartition(connCtx, "tcp", brokerAddr, p)
			if err != nil {
				return
			}
			defer conn.Close()

			if dl, ok := connCtx.Deadline(); ok {
				_ = conn.SetDeadline(dl)
			}

			oldest, err := conn.ReadFirstOffset()
			if err != nil {
				return
			}

			newest, err := conn.ReadLastOffset()
			if err != nil {
				return
			}

			resultChan <- partitionResult{oldest: oldest, newest: newest}
		}(p)
	}

	wg.Wait()
	close(resultChan)

	var beginningOffset, endOffset, size int64
	hasResult := false
	for result := range resultChan {
		if !hasResult || result.oldest < beginningOffset {
			beginningOffset = result.oldest
		}
		if !hasResult || result.newest > endOffset {
			endOffset = result.newest
		}
		hasResult = true
		size += result.newest - result.oldest
	}

	return beginningOffset, endOffset, size, nil
}

// GetPartitionOffset 获取特定分区特定类型的偏移量
func (s *KafkaService) GetPartitionOffset(clusterID uint, topicName string, partition int32, offsetType string) (int64, error) {
	cluster, err := s.getClusterByID(clusterID)
	if err != nil {
		return 0, fmt.Errorf("获取集群信息失败: %v", err)
	}

	brokers := strings.Split(cluster.BrokerServers, ",")
	if len(brokers) == 0 || strings.TrimSpace(brokers[0]) == "" {
		return 0, fmt.Errorf("未配置 Kafka broker 地址")
	}

	brokerAddr := strings.TrimSpace(brokers[0])
	if !strings.Contains(brokerAddr, ":") {
		return 0, fmt.Errorf("broker地址格式错误，应为host:port格式")
	}

	dialer := &kafka.Dialer{
		Timeout:   3 * time.Second,
		DualStack: false,
	}

	if err := applyKafkaSecurity(dialer, cluster); err != nil {
		return 0, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	partitionInfo, err := dialer.LookupPartition(ctx, "tcp", brokerAddr, topicName, int(partition))
	if err != nil {
		return 0, fmt.Errorf("查找分区信息失败: %v", err)
	}

	conn, err := dialer.DialPartition(ctx, "tcp", brokerAddr, partitionInfo)
	if err != nil {
		return 0, fmt.Errorf("连接分区失败: %v", err)
	}
	defer conn.Close()

	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	}

	var offset int64
	var offsetErr error

	switch offsetType {
	case "earliest":
		offset, offsetErr = conn.ReadFirstOffset()
		if offsetErr != nil {
			return 0, fmt.Errorf("获取最早偏移量失败: %v", offsetErr)
		}
		logger.Info("获取到最早偏移量: %d", offset)
	case "latest":
		offset, offsetErr = conn.ReadLastOffset()
		if offsetErr != nil {
			return 0, fmt.Errorf("获取最新偏移量失败: %v", offsetErr)
		}
		logger.Info("获取到最新偏移量: %d", offset)
	default:
		return 0, fmt.Errorf("无效的偏移量类型: %s", offsetType)
	}

	return offset, nil
}

// formatBytes 将字节数格式化为人类可读的字符串
func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
