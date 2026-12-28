package catalog

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type capacitySQLStep struct {
	sql     string
	columns []string
	row     []driver.Value
	args    []driver.Value
}

type capacitySQL struct {
	t     *testing.T
	steps []capacitySQLStep
}

func (s *capacitySQL) next(query string, args []driver.NamedValue) capacitySQLStep {
	s.t.Helper()
	if len(s.steps) == 0 {
		s.t.Fatalf("unexpected SQL: %s", query)
	}
	step := s.steps[0]
	s.steps = s.steps[1:]
	for _, part := range strings.Split(step.sql, "|") {
		if !strings.Contains(query, part) {
			s.t.Fatalf("SQL %q is missing %q", query, part)
		}
	}
	if step.args != nil {
		var values []driver.Value
		for _, arg := range args {
			values = append(values, arg.Value)
		}
		if !reflect.DeepEqual(values, step.args) {
			s.t.Fatalf("SQL %q args = %#v, want %#v", query, values, step.args)
		}
	}
	return step
}

func (s *capacitySQL) Connect(context.Context) (driver.Conn, error) { return s, nil }
func (s *capacitySQL) Driver() driver.Driver                        { return s }
func (s *capacitySQL) Open(string) (driver.Conn, error)             { return s, nil }
func (*capacitySQL) Close() error                                   { return nil }
func (*capacitySQL) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected SQL prepare")
}
func (s *capacitySQL) Begin() (driver.Tx, error) {
	s.next("BEGIN", nil)
	return s, nil
}
func (s *capacitySQL) Commit() error {
	s.next("COMMIT", nil)
	return nil
}
func (s *capacitySQL) Rollback() error {
	s.next("ROLLBACK", nil)
	return nil
}

func (s *capacitySQL) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	s.next(query, args)
	return driver.RowsAffected(1), nil
}

func (s *capacitySQL) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	step := s.next(query, args)
	return &capacitySQLRows{columns: step.columns, row: step.row}, nil
}

type capacitySQLRows struct {
	columns []string
	row     []driver.Value
}

func (r *capacitySQLRows) Columns() []string { return r.columns }
func (*capacitySQLRows) Close() error        { return nil }
func (r *capacitySQLRows) Next(dest []driver.Value) error {
	if r.row == nil {
		return io.EOF
	}
	copy(dest, r.row)
	r.row = nil
	return nil
}

func capacitySQLStore(t *testing.T, steps []capacitySQLStep) *Store {
	t.Helper()
	script := &capacitySQL{t: t, steps: steps}
	pool := sql.OpenDB(script)
	t.Cleanup(func() {
		_ = pool.Close()
		if len(script.steps) != 0 {
			t.Errorf("transaction did not execute %q", script.steps[0].sql)
		}
	})
	db, err := gorm.Open(mysql.New(mysql.Config{Conn: pool, SkipInitializeWithVersion: true}), &gorm.Config{
		DisableAutomaticPing: true, Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	return NewStore(db)
}

func capacityOperation() capacityReservation {
	return capacityReservation{
		OperationID: "operation-a", ProductID: "sample", ProjectID: "project", UserID: 11,
		RunnerID: "runner", VolumeID: "volume", TemplateID: "template", BindingRevision: "r1",
		Directory: "C:/fixture", AccountRef: "account", BudgetBytes: 50, State: "held", ReservedAt: 100,
	}
}

func volumeStep(active string, measured, used int64) capacitySQLStep {
	return capacitySQLStep{
		sql: "FROM `catalog_capacity_volumes`|FOR UPDATE", args: []driver.Value{"runner", "volume", int64(1)},
		columns: []string{"runner_id", "volume_id", "active_operation_id", "measured_at", "used_bytes"},
		row:     []driver.Value{"runner", "volume", active, measured, used},
	}
}

func operationStep(row *capacityReservation) capacitySQLStep {
	step := capacitySQLStep{
		sql: "FROM `catalog_capacity_reservations`", args: []driver.Value{"operation-a", int64(1)},
		columns: []string{"operation_id", "product_id", "project_id", "user_id", "runner_id", "volume_id", "template_id", "binding_revision", "directory", "account_ref", "budget_bytes", "state", "outcome", "reserved_at"},
	}
	if row != nil {
		step.row = []driver.Value{row.OperationID, row.ProductID, row.ProjectID, row.UserID, row.RunnerID, row.VolumeID,
			row.TemplateID, row.BindingRevision, row.Directory, row.AccountRef, int64(row.BudgetBytes), row.State, row.Outcome, row.ReservedAt}
	}
	return step
}

func capacityProductStep() capacitySQLStep {
	return capacitySQLStep{
		sql: "FROM `catalog_products`|FOR SHARE", args: []driver.Value{"sample", int64(1)},
		columns: []string{"id", "native_project_id", "native_repository_id"}, row: []driver.Value{"sample", "project", "repo"},
	}
}

func TestCapacityStoreSerializesReservationAndRejectsStaleVolumeFacts(t *testing.T) {
	for _, tc := range []struct {
		name   string
		active string
		usage  capacityUsage
		want   error
	}{
		{"first reservation", "", capacityUsage{measuredAt: 80, usedBytes: 75}, nil},
		{"already occupied by another operation", "operation-b", capacityUsage{}, errCapacityVolumeBusy},
		{"measurement before the committed ledger", "", capacityUsage{measuredAt: 45, usedBytes: 30}, errCapacityNotReady},
		{"same measurement with lower used bytes", "", capacityUsage{measuredAt: 50, usedBytes: 40}, errCapacityNotReady},
	} {
		t.Run(tc.name, func(t *testing.T) {
			steps := []capacitySQLStep{
				{sql: "BEGIN"},
				{sql: "INSERT INTO `catalog_capacity_volumes`|ON DUPLICATE KEY UPDATE"},
				volumeStep(tc.active, 50, 60), operationStep(nil),
			}
			if tc.active == "" {
				steps = append(steps, capacityProductStep(), capacitySQLStep{
					sql: "FROM `catalog_development_bindings`|FOR SHARE", args: []driver.Value{int64(11), "runner", int64(1)},
					columns: []string{"user_id", "runner_id"}, row: []driver.Value{int64(11), "runner"},
				})
			}
			if tc.want == nil {
				steps = append(steps,
					capacitySQLStep{sql: "INSERT INTO `catalog_capacity_reservations`"},
					capacitySQLStep{sql: "UPDATE `catalog_capacity_volumes`|active_operation_id|runner_id|volume_id",
						args: []driver.Value{"operation-a", "runner", "volume"}},
					capacitySQLStep{sql: "COMMIT"},
				)
			} else {
				steps = append(steps, capacitySQLStep{sql: "ROLLBACK"})
			}
			store := capacitySQLStore(t, steps)
			refreshed := false
			got, created, err := store.reserveCapacity(t.Context(), capacityOperation(), "repo", func() (capacityUsage, error) {
				refreshed = true
				return tc.usage, nil
			})
			if !errors.Is(err, tc.want) || created != (tc.want == nil) || refreshed != (tc.active == "") {
				t.Fatalf("reservation = %+v, created=%t, refreshed=%t, error=%v", got, created, refreshed, err)
			}
			if created && (got.State != "held" || got.ReservedAt <= tc.usage.measuredAt) {
				t.Fatalf("unexpected held record: %+v", got)
			}
		})
	}
}

func TestCapacityStoreFinishChecksOriginalHoldAndKeepsReconciledUsage(t *testing.T) {
	for _, tc := range []struct {
		name, active, state, outcome string
		fresh                        bool
		want                         error
	}{
		{"settle retained bytes", "operation-a", "held", "stopped", true, nil},
		{"measurement not after the operation", "operation-a", "held", "stopped", false, errCapacityFinish},
		{"late finished receipt never releases next hold", "operation-b", "finished", "stopped", true, nil},
		{"late mismatched receipt", "operation-b", "finished", "not_started", true, errCapacityConflict},
		{"old held record cannot end next hold", "operation-b", "held", "stopped", true, errCapacityFinish},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := capacityOperation()
			original.State = tc.state
			if tc.state == "finished" {
				original.Outcome = "stopped"
			}
			steps := []capacitySQLStep{{sql: "BEGIN"}, volumeStep(tc.active, 60, 40), operationStep(&original)}
			checksUsage := tc.state == "held" && tc.active == original.OperationID
			if checksUsage {
				steps = append(steps, capacityProductStep())
			}
			if tc.want == nil && checksUsage {
				steps = append(steps, capacitySQLStep{sql: "UPDATE `catalog_capacity_reservations`|outcome|state",
					args: []driver.Value{"stopped", "finished", "operation-a"}},
					capacitySQLStep{sql: "UPDATE `catalog_capacity_volumes`|active_operation_id|measured_at|used_bytes",
						args: []driver.Value{"", int64(150), int64(160), "runner", "volume"}},
				)
			}
			end := "COMMIT"
			if tc.want != nil {
				end = "ROLLBACK"
			}
			store := capacitySQLStore(t, append(steps, capacitySQLStep{sql: end}))
			reconciled := false
			got, err := store.finishCapacity(t.Context(), original, tc.outcome, func() (capacityUsage, error) {
				reconciled = true
				measuredAt := int64(100)
				if tc.fresh {
					measuredAt = 150
				}
				return capacityUsage{measuredAt: measuredAt, usedBytes: 160}, nil
			})
			if !errors.Is(err, tc.want) || reconciled != checksUsage || err == nil && got.State != "finished" {
				t.Fatalf("finish = %+v, reconciled=%t, error=%v", got, reconciled, err)
			}
		})
	}
}
