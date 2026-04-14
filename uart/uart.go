//go:build linux
// +build linux

package uart

import (
	"fmt"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

type UART struct {
	port string
	file *os.File
	fd   int

	currentAddress byte
}

// 🔧 создание и настройка
func New(port string) (*UART, error) {
	f, err := os.OpenFile(port, os.O_RDWR|unix.O_NOCTTY, 0666)
	if err != nil {
		return nil, err
	}

	u := &UART{
		port: port,
		file: f,
		fd:   int(f.Fd()),
	}

	if err := u.configure(); err != nil {
		return nil, err
	}

	return u, nil
}

// ⚙️ настройка termios
func (u *UART) configure() error {
	t, err := unix.IoctlGetTermios(u.fd, unix.TCGETS)
	if err != nil {
		return err
	}

	// скорость
	t.Ispeed = unix.B115200
	t.Ospeed = unix.B115200

	// 8 бит + parity + CMSPAR
	t.Cflag &^= unix.CSIZE
	t.Cflag |= unix.CS8 | unix.CREAD | unix.CLOCAL
	t.Cflag |= unix.PARENB | unix.CMSPAR
	t.Cflag &^= unix.CSTOPB

	// raw mode
	t.Lflag &^= unix.ICANON | unix.ECHO | unix.ISIG
	t.Iflag &^= unix.IXON | unix.IXOFF | unix.ICRNL
	t.Oflag &^= unix.OPOST

	// VMIN / VTIME
	t.Cc[unix.VMIN] = 0
	t.Cc[unix.VTIME] = 10

	return unix.IoctlSetTermios(u.fd, unix.TCSETS, t)
}

// 📤 parity управление

func (u *UART) setMark() error {
	t, _ := unix.IoctlGetTermios(u.fd, unix.TCGETS)
	t.Cflag |= unix.PARODD
	return unix.IoctlSetTermios(u.fd, unix.TCSETS, t)
}

func (u *UART) setSpace() error {
	t, _ := unix.IoctlGetTermios(u.fd, unix.TCGETS)
	t.Cflag &^= unix.PARODD
	return unix.IoctlSetTermios(u.fd, unix.TCSETS, t)
}

// 📤 отправка

func (u *UART) SendSpace(b byte) error {
	if err := u.setSpace(); err != nil {
		return err
	}
	_, err := u.file.Write([]byte{b})
	return err
}

func (u *UART) SendMark(b byte) error {
	if err := u.setMark(); err != nil {
		return err
	}

	time.Sleep(200 * time.Microsecond) // 👈 важно

	_, err := u.file.Write([]byte{b})
	return err
}

// 📡 установка текущего адреса
func (u *UART) SetCurrentAddress(addr byte) {
	u.currentAddress = addr
}

// 🚀 команда 5 (управление ключами)
func (u *UART) SendCommand5(addr byte, cmd byte) error {
	fmt.Printf("\n[%02X] → sending address\n", addr)

	u.SetCurrentAddress(addr)

	// 1. адрес
	if err := u.SendSpace(addr); err != nil {
		return err
	}

	if !u.waitForByte(0x35, 500*time.Millisecond) {
		return fmt.Errorf("no ACK (0x35)")
	}

	fmt.Printf("[%02X] → ACK received (35)\n", addr)

	// 🔥 2. отправляем КОМАНДУ 5 (SPACE!)
	fmt.Printf("[%02X] → sending CMD=5\n", addr)

	if err := u.SendSpace(0x05); err != nil {
		return err
	}

	if !u.waitForByte(0x05, 500*time.Millisecond) {
		return fmt.Errorf("no echo for command 5")
	}

	fmt.Printf("[%02X] → CMD5 confirmed\n", addr)

	// 🔥 3. отправляем уточнение (MARK!)
	fmt.Printf("[%02X] → sending DATA: %02X\n", addr, cmd)

	if err := u.SendMark(cmd); err != nil {
		return err
	}

	if !u.waitForByte(cmd, 500*time.Millisecond) {
		return fmt.Errorf("no echo for data")
	}

	fmt.Printf("[%02X] → command completed\n", addr)

	return nil
}

// ⏱ ожидание байта
func (u *UART) waitForByte(expected byte, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	buf := make([]byte, 1)

	for time.Now().Before(deadline) {
		n, err := u.file.Read(buf)
		if err != nil || n == 0 {
			continue
		}

		b := buf[0]
		fmt.Printf("[%02X] RX: %02X\n", u.currentAddress, b)

		if b == expected {
			return true
		}
	}

	return false
}

// 🔚 закрытие
func (u *UART) Close() {
	if u.file != nil {
		u.file.Close()
	}
}
