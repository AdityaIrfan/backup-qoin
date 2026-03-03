package helpers

import (
	"errors"
	"strconv"

	"github.com/Qoin-Digital-Indonesia/qoingohelper"
	"go.mongodb.org/mongo-driver/bson"
)

var (
	ListDocumentReconcileFilter = map[string]string{"TicketId": "TicketId", "Title": "Title", "FilenamesA": "Filenames.A", "FilenamesB": "Filenames.B", "Status": "Status"}
	ListDocumentReconcileSearch = map[string]string{"TicketId": "TicketId", "Title": "Title", "FilenamesA": "Filenames.A", "FilenamesB": "Filenames.B", "Status": "Status"}
	ListDocumentReconcileSort   = map[string]string{"Date": "CreatedAt"}
)

func ConstructSortQueryListV2(defaultSorting bson.D, sort, sortBy string, sortMap map[string]string) (bson.D, error) {
	if sort == "" && sortBy == "" {
		return defaultSorting, nil
	}

	if sort != "" && sortBy == "" {
		return nil, errors.New("sort by is required")
	}

	if sort == "" && sortBy != "" {
		return nil, errors.New("sort is required")
	}

	if sort != "ASC" && sort != "DSC" {
		return nil, errors.New("invalid sort value")
	}

	if _, ok := sortMap[sortBy]; !ok {
		return nil, errors.New("invalid sort by field")
	}

	ordBy := 1
	if sort == "DSC" {
		ordBy = -1
	}

	return bson.D{
		{
			Key:   sortMap[sortBy],
			Value: ordBy,
		},
	}, nil
}

func ConstructFilterQueryList(filterField, filterValue string, filterMap map[string]string, filter bson.M) error {
	if filterField != "" && filterValue == "" {
		return errors.New("filter value is required")
	}
	if filterField == "" && filterValue != "" {
		return errors.New("filter field is required")
	}

	if filterField != "" && filterValue != "" {
		if _, ok := filterMap[filterField]; ok {
			value := filterMap[filterField]

			filter[value] = filterValue
		} else {
			return errors.New("invalid filter field")
		}
	}

	return nil
}

func convertSucceededValueToInt32(v string) int32 {
	succeeded, err := strconv.ParseInt(v, 0, 32)
	if err != nil {
		qoingohelper.LoggerError(err)
	}
	return int32(succeeded)
}

func ConstructSearchQueryList(searchValue string, searchMap map[string]string, filter bson.M) error {
	if searchValue != "" {
		filter["$or"] = []bson.M{}
		for _, searchField := range searchMap {
			nestedFilter := bson.M{}
			nestedFilter["$regex"] = searchValue
			nestedFilter["$options"] = "i"
			filter["$or"] = append(filter["$or"].([]bson.M), bson.M{searchField: nestedFilter})
		}
	}

	return nil
}
