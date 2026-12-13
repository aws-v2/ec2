package transport

import (
	"fmt"
	"log"
	"net/http"

	application "ec2-api/internal/application"
	dto "ec2-api/internal/domain/dto"
	domain "ec2-api/internal/domain/instance"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type InstanceHandler struct {
	service *application.InstanceService
}

func NewInstanceHandler(service *application.InstanceService) *InstanceHandler {
	return &InstanceHandler{service: service}
}

func (h *InstanceHandler) RestartInstance(c *gin.Context) {
	instanceID := c.Param("id")
	userID := c.GetString("userID")

	err := h.service.RestartInstance(instanceID, userID)
	if err != nil {
		dto.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	dto.SendSuccess(c, http.StatusOK, fmt.Sprintf("Instance %s has been restarted", instanceID), nil)
}

type CreateInstanceRequest struct {
	Ram     int    `json:"ram"`
	Image   string `json:"image"`
	Cpu     int    `json:"cpu"`
	Storage int    `json:"storage"`
	Name    string `json:"name"`
	AMIID   string `json:"ami_id"`
}

func (h *InstanceHandler) DownloadPem(c *gin.Context) {
	instanceID := c.Param("id")
	sshKey, err := h.service.DownloadPem(c.Request.Context(), instanceID)
	if err != nil {
		dto.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.Header("Content-Type", "application/x-pem-file")
	c.Header("Content-Disposition", `attachment;filename="my-key.pem"`)
	// c.Header("Content-Length",strconv.Itoa(len(sshKey)))
	c.Data(http.StatusOK, "application/x-pem-file", []byte(sshKey))
	dto.SendSuccess(c, http.StatusOK, "Instance creation started", []byte(sshKey))

}
func (h *InstanceHandler) CreateInstance(c *gin.Context) {
	var reqObj CreateInstanceRequest
	if err := c.ShouldBindJSON(&reqObj); err != nil {
		dto.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	if reqObj.AMIID != "" && reqObj.Image == "" {

	}

	var req domain.CreateInstanceRequest
	req.Profile = "vanilla"

	if reqObj.AMIID != "" && reqObj.Image == "" {
		req.Profile = "custom_ami"
		req.CustomAMIID = reqObj.AMIID

	}

	userID := c.GetString("userID")
	req.Specs = domain.VMSpecs{
		CPU:     reqObj.Cpu,
		RAM:     reqObj.Ram,
		Storage: 10,
	}
	req.Image = reqObj.Image
	req.Name = reqObj.Name



//  {
// 	ForwardingPort:0 
// 	EnvParams:map[] 
// 	RDSParticulars:map[] 
// 	Name:xxx 
// 	ResourceID: 
// 	Image:ubuntu-22.04 
// 	Specs:{CPU:2 RAM:2048 Storage:10} 
// 	Profile:vanilla SessionID: Assets:[] Config:[] CustomAMIID:}




	log.Printf("Create instance request: %v", req)
	instance, err := h.service.CreateInstance(c.Request.Context(), &req, userID)
	if err != nil {
		dto.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}
	dto.SendSuccess(c, http.StatusAccepted, "Instance creation started", instance)
}

func (h *InstanceHandler) GetInstance(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("userID")
	sessionID := uuid.New().String()
	instance, err := h.service.GetInstance(id, userID)
	instance.SessionID = sessionID
	if err != nil {
		if err == dto.ErrInstanceNotFound {
			dto.SendError(c, http.StatusNotFound, "instance not found")
			return
		}
		dto.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}
	dto.SendSuccess(c, http.StatusOK, "Instance retrieved successfully", instance)
}

func (h *InstanceHandler) ListInstances(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		dto.SendError(c, http.StatusUnauthorized, "missing user identity")
		return
	}

	instances, err := h.service.ListInstances(userID)
	if err != nil {
		dto.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	if instances == nil {
		instances = []*domain.Instance{}
	}

	dto.SendSuccess(c, http.StatusOK, "Instances retrieved successfully", instances)
}

func (h *InstanceHandler) StopInstance(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("userID")
	sessionID := uuid.New().String()

	if err := h.service.StopInstance(id, userID, sessionID); err != nil {
		if err == dto.ErrInstanceNotFound {
			dto.SendError(c, http.StatusNotFound, "instance not found")
			return
		}
		dto.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	dto.SendSuccess(c, http.StatusOK, "instance stopped", nil)
}

func (h *InstanceHandler) StartInstance(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("userID")
	sessionID := uuid.New().String()
	if err := h.service.StartInstance(id, userID, sessionID); err != nil {
		if err == dto.ErrInstanceNotFound {
			dto.SendError(c, http.StatusNotFound, "instance not found")
			return
		}
		dto.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	dto.SendSuccess(c, http.StatusOK, "instance started", nil)
}

func (h *InstanceHandler) DeleteInstance(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("userID")
	if err := h.service.DeleteInstance(id, userID); err != nil {
		if err == dto.ErrInstanceNotFound {
			dto.SendError(c, http.StatusNotFound, "instance not found")
			return
		}
		dto.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	dto.SendSuccess(c, http.StatusOK, "instance terminated", nil)
}
func (h *InstanceHandler) GetStatusChecks(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("userID")
	checks, err := h.service.GetStatusChecks(id, userID)
	if err != nil {
		if err == dto.ErrInstanceNotFound {
			dto.SendError(c, http.StatusNotFound, "instance not found")
			return
		}
		dto.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	dto.SendSuccess(c, http.StatusOK, "Status checks retrieved successfully", checks)
}

func (h *InstanceHandler) GetMetrics(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("userID")
	metrics, err := h.service.GetMetrics(id, userID)
	if err != nil {
		if err == dto.ErrInstanceNotFound {
			dto.SendError(c, http.StatusNotFound, "instance not found")
			return
		}
		dto.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	dto.SendSuccess(c, http.StatusOK, "Metrics retrieved successfully", metrics)
}

func (h *InstanceHandler) GetTags(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("userID")
	tags, err := h.service.GetTags(id, userID)
	if err != nil {
		if err == dto.ErrInstanceNotFound {
			dto.SendError(c, http.StatusNotFound, "instance not found")
			return
		}
		dto.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	if tags == nil {
		tags = []*domain.InstanceTag{}
	}

	dto.SendSuccess(c, http.StatusOK, "Tags retrieved successfully", tags)
}

func (h *InstanceHandler) ListAMIs(c *gin.Context) {
	userID := c.GetString("userID") // set by your auth middleware
	if userID == "" {
		log.Printf("userid seems  to be empty")
		dto.SendError(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	log.Printf("userid seems  to be not empty %s", userID)

	images, err := h.service.ListAMIs(userID)
	if err != nil {
		log.Printf("list amis for user %s: %v", userID, err)
		dto.SendError(c, http.StatusInternalServerError, "failed to list images")
		return
	}

	dto.SendSuccess(c, http.StatusOK, "images retrieved successfully", images)
}

func (h *InstanceHandler) CreateAMIImage(c *gin.Context) {
	vmid := c.Param("id")

	userID := c.GetString("userID")
	var req domain.AMIImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.SendError(c, http.StatusBadRequest, err.Error())
		return
	}
	req.InstanceID = vmid
	req.UserID = userID

	img, err := h.service.CreateAMIImage(req)
	if err != nil {
		if err == dto.ErrInstanceNotFound {
			dto.SendError(c, http.StatusNotFound, "instance not found")
			return
		}
		dto.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	dto.SendSuccess(c, http.StatusOK, "IMA created successfully", img)

}
func (h *InstanceHandler) AddOrUpdateTag(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("userID")

	var tag domain.InstanceTag
	if err := c.ShouldBindJSON(&tag); err != nil {
		dto.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.AddOrUpdateTag(id, userID, &tag); err != nil {
		if err == dto.ErrInstanceNotFound {
			dto.SendError(c, http.StatusNotFound, "instance not found")
			return
		}
		dto.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	dto.SendSuccess(c, http.StatusOK, "Tag added/updated successfully", nil)
}

func (h *InstanceHandler) DeleteTag(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("userID")
	key := c.Param("key")

	if err := h.service.DeleteTag(id, userID, key); err != nil {
		if err == dto.ErrInstanceNotFound {
			dto.SendError(c, http.StatusNotFound, "instance not found")
			return
		}
		dto.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	dto.SendSuccess(c, http.StatusOK, "Tag deleted successfully", nil)
}

func (h *InstanceHandler) AssignVPC(c *gin.Context) {
	instanceID := c.Param("id")
	userID := c.GetString("userID")

	var req struct {
		VPCID string `json:"vpc_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.AssignVPC(c.Request.Context(), userID, instanceID, req.VPCID, map[string]any{}, map[string]string{}); err != nil {
		if err == dto.ErrInstanceNotFound {
			dto.SendError(c, http.StatusNotFound, "instance not found")
			return
		}
		dto.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	dto.SendSuccess(c, http.StatusOK, "instance moved to new VPC", nil)
}

func (h *InstanceHandler) CreateScalingPolicy(c *gin.Context) {
	userID := c.GetString("userID")

	var req domain.ScalingPolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.CreateScalingPolicy(c.Request.Context(), userID, &req); err != nil {
		dto.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	dto.SendSuccess(c, http.StatusAccepted, "Scaling policy creation event published", nil)
}

func (h *InstanceHandler) GetScalingPolicies(c *gin.Context) {
	userID := c.GetString("userID")

	policies, err := h.service.GetScalingPolicies(c.Request.Context(), userID)
	if err != nil {
		dto.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	if policies == nil {
		policies = []domain.ScalingPolicy{}
	}

	dto.SendSuccess(c, http.StatusOK, "Scaling policies retrieved successfully", policies)
}

func (h *InstanceHandler) UpdateScalingPolicy(c *gin.Context) {
	userID := c.GetString("userID")
	policyID := c.Param("id")

	var req domain.UpdateScalingPolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.UpdateScalingPolicy(c.Request.Context(), userID, policyID, &req); err != nil {
		dto.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	dto.SendSuccess(c, http.StatusAccepted, "Scaling policy update event published", nil)
}

func (h *InstanceHandler) DeleteScalingPolicy(c *gin.Context) {
	userID := c.GetString("userID")
	policyID := c.Param("id")

	if err := h.service.DeleteScalingPolicy(c.Request.Context(), userID, policyID); err != nil {
		dto.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	dto.SendSuccess(c, http.StatusAccepted, "Scaling policy delete event published", nil)
}
