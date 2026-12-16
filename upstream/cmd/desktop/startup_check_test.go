package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func createTestDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec("CREATE TABLE IF NOT EXISTS t (id INTEGER PRIMARY KEY, v TEXT)"); err != nil {
		db.Close()
		return nil, err
	}
	return db, db.Close()
}

func TestSingleInstanceLock(t *testing.T) {
	dir := t.TempDir()
	release, err := acquireSingleInstanceLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	// 同进程再次获取应允许（陈旧锁检测排除自身）
	release2, err := acquireSingleInstanceLock(dir)
	if err != nil {
		t.Fatalf("同进程重复获取应允许: %v", err)
	}
	if err := release2(); err != nil {
		t.Fatal(err)
	}
	if err := release(); err != nil {
		t.Fatal(err)
	}
	// 释放后可重新获取
	if _, err := acquireSingleInstanceLock(dir); err != nil {
		t.Fatal(err)
	}
}

func TestSingleInstanceLock_RejectsLiveOtherProcess(t *testing.T) {
	dir := t.TempDir()
	// 写入当前进程 PID（模拟另一个存活实例，但非自身 pid 语义通过不同目录锁模拟）
	otherPID := os.Getpid()
	// 用父进程 PID 保证存活且非自身
	ppid := os.Getppid()
	if err := os.WriteFile(filepath.Join(dir, "lock.pid"), []byte(strconv.Itoa(ppid)), 0o600); err != nil {
		t.Fatal(err)
	}
	if ppid == otherPID {
		t.Skip("父进程与自身相同，无法模拟")
	}
	if _, err := acquireSingleInstanceLock(dir); err == nil {
		t.Fatal("存活其他实例应被拒绝")
	}
}

func TestCheckSQLiteIntegrity(t *testing.T) {
	dir := t.TempDir()
	// 无数据库文件时跳过
	if err := checkSQLiteIntegrity(dir); err != nil {
		t.Fatalf("无数据库应跳过: %v", err)
	}
	// 新建一个完整 SQLite 数据库
	if _, err := createTestDB(filepath.Join(dir, "lite.db")); err != nil {
		t.Fatal(err)
	}
	if err := checkSQLiteIntegrity(dir); err != nil {
		t.Fatalf("完整数据库应通过: %v", err)
	}
	// 写入损坏文件
	if err := os.WriteFile(filepath.Join(dir, "lite.db"), []byte("not-a-sqlite-db"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := checkSQLiteIntegrity(dir); err == nil {
		t.Fatal("损坏数据库应报错")
	}
}
