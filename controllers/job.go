package controllers

import (
	"datax-admin/services"
	"datax-admin/types"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// JobController 任务控制器
type JobController struct {
	jobService *services.JobService
}

// NewJobController 创建任务控制器
func NewJobController() *JobController {
	return &JobController{
		jobService: services.NewJobService(),
	}
}

// CreateJob 创建任务
func (c *JobController) CreateJob(ctx *gin.Context) {
	var req types.CreateJobRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := ctx.GetUint("userID")
	if err := c.jobService.CreateJob(&req, userID); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "任务创建成功"})
}

// UpdateJob 更新任务
func (c *JobController) UpdateJob(ctx *gin.Context) {
	jobID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的任务ID"})
		return
	}

	var req types.UpdateJobRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := ctx.GetUint("userID")
	if err := c.jobService.UpdateJob(uint(jobID), &req, userID); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "任务更新成功"})
}

// DeleteJob 删除任务
func (c *JobController) DeleteJob(ctx *gin.Context) {
	jobID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的任务ID"})
		return
	}

	if err := c.jobService.DeleteJob(uint(jobID)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "任务删除成功"})
}

// StartJob 启动任务
func (c *JobController) StartJob(ctx *gin.Context) {
	jobID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的任务ID"})
		return
	}

	if err := c.jobService.StartJob(uint(jobID)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "任务启动成功"})
}

// StopJob 停止任务
func (c *JobController) StopJob(ctx *gin.Context) {
	jobID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的任务ID"})
		return
	}

	if err := c.jobService.StopJob(uint(jobID)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "任务停止成功"})
}

// GetJobList 获取任务列表
func (c *JobController) GetJobList(ctx *gin.Context) {
	var req types.JobListRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := c.jobService.GetJobList(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

// GetJobHistoryList 获取任务执行历史列表
func (c *JobController) GetJobHistoryList(ctx *gin.Context) {
	var req types.JobHistoryListRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := c.jobService.GetJobHistoryList(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

// GetJobHistoryDetail 获取任务执行历史详情
func (c *JobController) GetJobHistoryDetail(ctx *gin.Context) {
	historyID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的历史记录ID"})
		return
	}

	resp, err := c.jobService.GetJobHistoryDetail(uint(historyID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

// CancelJobHistory 手动停止正在运行中的任务执行记录
func (c *JobController) CancelJobHistory(ctx *gin.Context) {
	historyID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的历史记录ID"})
		return
	}

	if err := c.jobService.CancelExecution(uint(historyID)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "已发送停止指令"})
}

// StreamJobHistoryLog 通过 SSE 实时推送任务执行日志
func (c *JobController) StreamJobHistoryLog(ctx *gin.Context) {
	historyID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的历史记录ID"})
		return
	}

	ctx.Header("Content-Type", "text/event-stream; charset=utf-8")
	ctx.Header("Cache-Control", "no-cache")
	ctx.Header("Connection", "keep-alive")
	ctx.Header("X-Accel-Buffering", "no")
	ctx.Status(http.StatusOK)

	writeSSE := func(event string, payload any) bool {
		data, marshalErr := json.Marshal(payload)
		if marshalErr != nil {
			return false
		}
		if _, writeErr := fmt.Fprintf(ctx.Writer, "event: %s\ndata: %s\n\n", event, data); writeErr != nil {
			return false
		}
		ctx.Writer.Flush()
		return true
	}

	type streamPayload struct {
		Output   string `json:"output"`
		Error    string `json:"error"`
		Status   int    `json:"status"`
		Duration int64  `json:"duration"`
	}

	history, err := c.jobService.GetJobHistoryDetail(uint(historyID))
	if err != nil {
		writeSSE("error", gin.H{"error": "获取执行记录失败"})
		return
	}

	lastOutput := history.Output
	lastError := history.Error
	lastStatus := history.Status

	payload := streamPayload{
		Output:   history.Output,
		Error:    history.Error,
		Status:   history.Status,
		Duration: history.Duration,
	}
	if !writeSSE("log", payload) {
		return
	}
	if history.Status != -1 {
		writeSSE("done", payload)
		return
	}

	ticker := time.NewTicker(400 * time.Millisecond)
	defer ticker.Stop()
	idleTicks := 0

	for {
		select {
		case <-ctx.Request.Context().Done():
			return
		case <-ticker.C:
			current, fetchErr := c.jobService.GetJobHistoryDetail(uint(historyID))
			if fetchErr != nil {
				writeSSE("error", gin.H{"error": "读取日志失败"})
				return
			}

			changed := current.Output != lastOutput || current.Error != lastError || current.Status != lastStatus
			if changed {
				idleTicks = 0
				lastOutput = current.Output
				lastError = current.Error
				lastStatus = current.Status
				p := streamPayload{
					Output:   current.Output,
					Error:    current.Error,
					Status:   current.Status,
					Duration: current.Duration,
				}
				if !writeSSE("log", p) {
					return
				}
				if current.Status != -1 {
					writeSSE("done", p)
					return
				}
			} else if current.Status != -1 {
				writeSSE("done", streamPayload{
					Output:   current.Output,
					Error:    current.Error,
					Status:   current.Status,
					Duration: current.Duration,
				})
				return
			} else {
				idleTicks++
				if idleTicks >= 35 { // ~14s 保活注释，防止反向代理超时断开
					idleTicks = 0
					if _, pingErr := fmt.Fprint(ctx.Writer, ": ping\n\n"); pingErr != nil {
						return
					}
					ctx.Writer.Flush()
				}
			}
		}
	}
}

// ExecuteJob 执行任务
func (c *JobController) ExecuteJob(ctx *gin.Context) {
	jobID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "无效的任务ID"})
		return
	}

	if err := c.jobService.ExecuteJob(uint(jobID)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "任务执行成功"})
}

// CleanJobHistory 清理任务历史
func (c *JobController) CleanJobHistory(ctx *gin.Context) {
	var req struct {
		Days int `json:"days" binding:"required,min=-1"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var beforeTime time.Time
	if req.Days == -1 {
		// 清理全部历史
		beforeTime = time.Time{}
	} else {
		beforeTime = time.Now().AddDate(0, 0, -req.Days)
	}

	if err := c.jobService.CleanJobHistory(beforeTime); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "清理任务历史成功"})
}

// ExecuteJobs 批量执行任务
func (c *JobController) ExecuteJobs(ctx *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required,min=1"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for _, jobID := range req.IDs {
		if err := c.jobService.ExecuteJob(jobID); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "批量执行任务成功"})
}
