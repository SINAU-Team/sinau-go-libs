package httpctx

import (
	"github.com/SINAU-Team/sinau/libs/security"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func SetClaims(c *gin.Context, cl security.Claims) {
	c.Set("claims", cl)
}

func GetClaims(c *gin.Context) (security.Claims, bool) {
	val, ok := c.Get("claims")
	if !ok {
		return security.Claims{}, false
	}
	cl, ok := val.(security.Claims)
	if !ok {
		return security.Claims{}, false
	}
	return cl, true
}

func GetUserID(c *gin.Context) (uuid.UUID, bool) {
	cl, ok := GetClaims(c)
	if !ok || cl.UserID == "" {
		return uuid.Nil, false
	}
	uid, err := uuid.Parse(cl.UserID)
	if err != nil || uid == uuid.Nil {
		return uuid.Nil, false
	}
	return uid, true
}

func GetSchoolID(c *gin.Context) (uuid.UUID, bool) {
	cl, ok := GetClaims(c)
	if !ok || cl.SchoolID == "" {
		return uuid.Nil, false
	}
	sid, err := uuid.Parse(cl.SchoolID)
	if err != nil || sid == uuid.Nil {
		return uuid.Nil, false
	}
	return sid, true
}

func GetUserSchoolID(c *gin.Context) (uuid.UUID, bool) {
	cl, ok := GetClaims(c)
	if !ok || cl.UserSchoolID == "" {
		return uuid.Nil, false
	}
	usID, err := uuid.Parse(cl.UserSchoolID)
	if err != nil || usID == uuid.Nil {
		return uuid.Nil, false
	}
	return usID, true
}

func GetUserRoleName(c *gin.Context) (string, bool) {
	cl, ok := GetClaims(c)
	if !ok || cl.UserSchoolRole == "" {
		return "", false
	}
	return cl.UserSchoolRole, true
}

func GetUserRoleID(c *gin.Context) (int, bool) {
	cl, ok := GetClaims(c)
	if !ok || cl.RoleID == 0 {
		return 0, false
	}
	return cl.RoleID, true
}
func GetDetailStudentID(c *gin.Context) (uuid.UUID, bool) {
	cl, ok := GetClaims(c)
	if !ok || cl.DetailStudent == "" {
		return uuid.Nil, false
	}
	stID, err := uuid.Parse(cl.DetailStudent)
	if err != nil || stID == uuid.Nil {
		return uuid.Nil, false
	}
	return stID, true
}

func GetDetailTeacherID(c *gin.Context) (uuid.UUID, bool) {
	cl, ok := GetClaims(c)
	if !ok || cl.DetailTeacher == "" {
		return uuid.Nil, false
	}
	tID, err := uuid.Parse(cl.DetailTeacher)
	if err != nil || tID == uuid.Nil {
		return uuid.Nil, false
	}
	return tID, true
}
