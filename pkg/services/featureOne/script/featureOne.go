package scpFeatureOne

import (
	"go_template_v3/pkg/config"
	mdlFeatureOne "go_template_v3/pkg/services/featureOne/model"
)

func GetAllData() *[]mdlFeatureOne.SampleModel {
	dbResult := &[]mdlFeatureOne.SampleModel{}
	config.DBConnList[2].Table("oasis.brand").Find(dbResult)
	return dbResult
}
