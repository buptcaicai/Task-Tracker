package handlers

import (
   "net/http"
   "strconv"
   "time"

   "github.com/gin-gonic/gin"
   "task-tracker-backend/config"
   "task-tracker-backend/models"
)

type CreateProjectRequest struct {
   Name        string     `json:"name" binding:"required"`
   Description string     `json:"description"`
   StartDate   *time.Time `json:"start_date"`
   EndDate     *time.Time `json:"end_date"`
}

type UpdateProjectRequest struct {
   Name        string     `json:"name"`
   Description string     `json:"description"`
   Status      string     `json:"status"`
   StartDate   *time.Time `json:"start_date"`
   EndDate     *time.Time `json:"end_date"`
}

func GetProjects(c *gin.Context) {
   var projects []models.Project
   if err := config.DB.Preload("Owner").Find(&projects).Error; err != nil {
      c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch projects"})
      return
   }

   c.JSON(http.StatusOK, gin.H{"projects": projects})
}

func CreateProject(c *gin.Context) {
   userID := c.GetUint("user_id")
   var req CreateProjectRequest

   if err := c.ShouldBindJSON(&req); err != nil {
      c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
      return
   }

   project := models.Project{
      Name:        req.Name,
      Description: req.Description,
      Status:      models.ProjectStatusActive,
      StartDate:   req.StartDate,
      EndDate:     req.EndDate,
      OwnerID:     userID,
   }

   if err := config.DB.Create(&project).Error; err != nil {
      c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create project"})
      return
   }

   c.JSON(http.StatusCreated, gin.H{
      "message": "Project created successfully",
      "project": project,
   })
}

func GetProject(c *gin.Context) {
   id := c.Param("id")
   projectID, err := strconv.ParseUint(id, 10, 32)
   if err != nil {
      c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
      return
   }

   var project models.Project
   if err := config.DB.Preload("Owner").First(&project, projectID).Error; err != nil {
      c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
      return
   }

   c.JSON(http.StatusOK, gin.H{"project": project})
}

func UpdateProject(c *gin.Context) {
   id := c.Param("id")
   projectID, err := strconv.ParseUint(id, 10, 32)
   if err != nil {
      c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
      return
   }

   var req UpdateProjectRequest
   if err := c.ShouldBindJSON(&req); err != nil {
      c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
      return
   }

   var project models.Project
   if err := config.DB.First(&project, projectID).Error; err != nil {
      c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
      return
   }

   // Update fields
   if req.Name != "" {
      project.Name = req.Name
   }
   if req.Description != "" {
      project.Description = req.Description
   }
   if req.Status != "" {
      project.Status = models.ProjectStatus(req.Status)
   }
   if req.StartDate != nil {
      project.StartDate = req.StartDate
   }
   if req.EndDate != nil {
      project.EndDate = req.EndDate
   }

   if err := config.DB.Save(&project).Error; err != nil {
      c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update project"})
      return
   }

   c.JSON(http.StatusOK, gin.H{
      "message": "Project updated successfully",
      "project": project,
   })
}

func DeleteProject(c *gin.Context) {
   id := c.Param("id")
   projectID, err := strconv.ParseUint(id, 10, 32)
   if err != nil {
      c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
      return
   }

   var project models.Project
   if err := config.DB.First(&project, projectID).Error; err != nil {
      c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
      return
   }

   if err := config.DB.Delete(&project).Error; err != nil {
      c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete project"})
      return
   }

   c.JSON(http.StatusOK, gin.H{"message": "Project deleted successfully"})
}

func GetProjectTasks(c *gin.Context) {
   id := c.Param("id")
   projectID, err := strconv.ParseUint(id, 10, 32)
   if err != nil {
      c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
      return
   }

   var tasks []models.Task
   if err := config.DB.Where("project_id = ?", projectID).Preload("AssignedUser").Find(&tasks).Error; err != nil {
      c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch project tasks"})
      return
   }

   c.JSON(http.StatusOK, gin.H{"tasks": tasks})
}
