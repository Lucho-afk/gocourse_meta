package meta

import (		
	"strconv"
)

type Meta struct {
	TotalCount int `json:"total_count"`
	Page int `json:"page"`
	PerPage int `json:"per_page"`
	PageCount int `json:"page_count"`
}

func New(page, perPage, total int, pagLimitDefault string) (*Meta, error) {
	if perPage <= 0 {
		var err error
		perPage, err = strconv.Atoi(pagLimitDefault)
		if err != nil {
			return nil, err
		}
	}

	pageCount := 0
	if total > 0 {
		pageCount = (total + perPage - 1) / perPage
		if page > pageCount {
			page = pageCount
		}
	}
	if page < 1 {
		page = 1
	}
	
	return &Meta{
		TotalCount: total,
		Page: page,
		PerPage: perPage,
		PageCount: pageCount,
	}, nil
}

func (m *Meta) Offset() int {
	return (m.Page - 1) * m.PerPage
}

func (m *Meta) Limit() int {
	return m.PerPage
}

