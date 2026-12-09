//go:build !windows

package main

func prepareLaunch() (bool, error) { return false, nil }

func waitForClose() {}
