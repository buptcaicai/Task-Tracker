package handlers

import (
   "net/http"
   "strconv"
   "time"

   "github.com/gin-gonic/gin"
   "task-tracker-backend/config"
   "task-tracker-backend/models"
)

type CreateTaskRequest struct {
   Title       string     `json:"title" binding:"required"`
   Description string     `json:"description"`
   Priority    string     `json:"priority"`
   DueDate     *time.Time `json:"due_date"`
   AssignedTo  uint       `json:"assigned_to"`
   ProjectID   uint       `json:"project_id" binding:"required"`
}

type UpdateTaskRequest struct {
   Title       string     `json:"title"`
   Description string     `json:"description"`
   Status      string     `json:"status"`
   Priority    string     `json:"priority"`
   DueDate     *time.Time `json:"due_date"`
   AssignedTo  uint       `json:"assigned_to"`
}

type UpdateTaskStatusRequest struct {
   Status string `json:"status" binding:"required"`
}

func GetTasks(c *gin.Context) {
   var tasks []models.Task
   if err := config.DB.Preload("AssignedUser").Preload("Project").Preload("Creator").Find(&tasks).Error; err != nil {
      c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch tasks"})
      return
   }

   c.JSON(http.StatusOK, gin.H{"tasks": tasks})
}

func CreateTask(c *gin.Context) {
   userID := c.GetUint("user_id")
   var req CreateTaskRequest

   if err := c.ShouldBindJSON(&req); err != nil {
      c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
      return
   }

   // Set default priority if not provided
   priority := models.TaskPriorityMedium
   if req.Priority != "" {
      priority = models.TaskPriority(req.Priority)
   }

   task := models.Task{
      Title:       req.Title,
      Description: req.Description,
      Status:      models.TaskStatusTodo,
      Priority:    priority,
      DueDate:     req.DueDate,
      AssignedTo:  req.AssignedTo,
      ProjectID:   req.ProjectID,
      CreatedBy:   userID,
   }

   if err := config.DB.Create(&task).Error; err != nil {
      c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create task"})
      return
   }

   c.JSON(http.StatusCreated, gin.H{
      "message": "Task created successfully",
      "task":    task,
   })
}

func GetTask(c *gin.Context) {
   id := c.Param("id")
   taskID, err := strconv.ParseUint(id, 10, 32)
   if err != nil {
      c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
      return
   }

   var task models.Task
   if err := config.DB.Preload("AssignedUser").Preload("Project").Preload("Creator").First(&task, taskID).Error; err != nil {
      c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
      return
   }

   c.JSON(http.StatusOK, gin.H{"task": task})
}

func UpdateTask(c *gin.Context) {
   id := c.Param("id")
   taskID, err := strconv.ParseUint(id, 10, 32)
   if err != nil {
      c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
      return
   }

   var req UpdateTaskRequest
   if err := c.ShouldBindJSON(&req); err != nil {
      c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
      return
   }

   var task models.Task
   if err := config.DB.First(&task, taskID).Error; err != nil {
      c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
      return
   }

   // Update fields
   if req.Title != "" {
      task.Title = req.Title
   }
   if req.Description != "" {
      task.Description = req.Description
   }
   if req.Status != "" {
      task.Status = models.TaskStatus(req.Status)
   }
   if req.Priority != "" {
      task.Priority = models.TaskPriority(req.Priority)
   }
   if req.DueDate != nil {
      task.DueDate = req.DueDate
   }
   if req.AssignedTo != 0 {
      task.AssignedTo = req.AssignedTo
   }

   if err := config.DB.Save(&task).Error; err != nil {
      c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update task"})
      return
   }

   c.JSON(http.StatusOK, gin.H{
      "message": "Task updated successfully",
      "task":    task,
   })
}

func DeleteTask(c *gin.Context) {
   id := c.Param("id")
   taskID, err := strconv.ParseUint(id, 10, 32)
   if err != nil {
      c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
      return
   }

   var task models.Task
   if err := config.DB.First(&task, taskID).Error; err != nil {
      c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
      return
   }

   if err := config.DB.Delete(&task).Error; err != nil {
      c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete task"})
      return
   }

   c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
}

func UpdateTaskStatus(c *gin.Context) {
   id := c.Param("id")
   taskID, err := strconv.ParseUint(id, 10, 32)
   if err != nil {
      c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
      return
   }

   var req UpdateTaskStatusRequest
   if err := c.ShouldBindJSON(&req); err != nil {
      c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
      return
   }

   var task models.Task
   if err := config.DB.First(&task, taskID).Error; err != nil {
      c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
      return
   }

   task.Status = models.TaskStatus(req.Status)

   if err := config.DB.Save(&task).Error; err != nil {
      c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update task status"})
      return
   }

   c.JSON(http.StatusOK, gin.H{
      "message": "Task status updated successfully",
      "task":    task,
   })
}
