// Package numrule 单据号原子分配
package numrule

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/YunBright/ClearTrade/backend/internal/errs"
	"gorm.io/gorm"
)

// Allocator 单据号分配器
type Allocator struct {
	db *gorm.DB
}

// New 构造
func New(db *gorm.DB) *Allocator { return &Allocator{db: db} }

// NextDocNo 原子地读取并自增 sys_number_rule，格式化返回
// docType: SO/CS/ST/PO/CT/RECEIPT/PAYMENT
// branchID: 可为空（用 sys_number_rule.branch_segment 兜底）
// bizDate: 业务日期
func (a *Allocator) NextDocNo(ctx context.Context, docType string, branchID *int64, bizDate time.Time) (string, error) {
	var (
		prefix      string
		dateFormat  string
		seqLength   int
		branchSeg   string
		currentSeq  int
	)

	// 行锁 + 读
	err := a.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row struct {
			Prefix        string
			DateFormat    string
			SeqLength     int
			BranchSegment *string
			CurrentSeq    int
		}
		if err := tx.Raw(`SELECT prefix, date_format, seq_length, branch_segment, current_seq
		                  FROM sys_number_rule WHERE doc_type = ? FOR UPDATE`, docType).Scan(&row).Error; err != nil {
			return err
		}
		if row.Prefix == "" {
			return errs.New("RULE_NOT_FOUND", "单据类型 "+docType+" 的编号规则未配置", 500)
		}
		prefix = row.Prefix
		dateFormat = row.DateFormat
		seqLength = row.SeqLength
		if seqLength < 1 {
			seqLength = 4
		}
		if row.BranchSegment != nil {
			branchSeg = *row.BranchSegment
		} else {
			branchSeg = "000"
		}
		currentSeq = row.CurrentSeq

		// 自增
		if err := tx.Exec(`UPDATE sys_number_rule SET current_seq = current_seq + 1 WHERE doc_type = ?`, docType).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return "", err
	}

	// 分支段：取 branch.code 的右 3 位
	if branchID != nil {
		var code string
		if err := a.db.WithContext(ctx).Raw(`SELECT code FROM branch WHERE id = ?`, *branchID).Scan(&code).Error; err == nil && code != "" {
			branchSeg = rightPad(code, 3, "0")
		}
	}

	// 日期格式
	datePart := formatDate(bizDate, dateFormat)

	docNo := fmt.Sprintf("%s-%s-%s-%0*d", prefix, branchSeg, datePart, seqLength, currentSeq+1)
	return docNo, nil
}

func rightPad(s string, n int, pad string) string {
	if len(s) >= n {
		return s[len(s)-n:]
	}
	return fmt.Sprintf("%s%s", strings.Repeat(pad, n-len(s)), s)
}

func formatDate(d time.Time, format string) string {
	switch format {
	case "YYYYMMDD":
		return d.Format("20060102")
	case "YYYY-MM-DD":
		return d.Format("2006-01-02")
	case "YYYYMM":
		return d.Format("200601")
	default:
		return d.Format("2006-01-02")
	}
}
