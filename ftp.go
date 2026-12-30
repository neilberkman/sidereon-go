package sidereon

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	ftpFileUnavailable = 550
	maxFTPLineBytes    = 8 << 10
	maxFTPReplyBytes   = 64 << 10
)

// FTPReplyError reports an FTP server that refused a step of a download. Reply
// 550 to RETR or LIST, the commands that name the file or the folder, is an
// HTTPStatusError with status 404 instead: it is not there. At any other step,
// such as the login or the end of the data, 550 does not say that. A reply below 500, such as 421 for too many users, leads to another
// attempt, as a broken connection, a malformed reply and a timeout do; 550 and
// every other reply from 500 on do not.
type FTPReplyError struct {
	// Code is the reply code of the server.
	Code int
	// URL is the requested address.
	URL string
}

// Error returns the reply code and the address.
func (e *FTPReplyError) Error() string {
	if e == nil {
		return "sidereon: FTP reply refused"
	}
	return fmt.Sprintf("sidereon: FTP reply %d for %s", e.Code, e.URL)
}

// ftpSession is the control connection of one anonymous download.
type ftpSession struct {
	acquirer *HTTPAcquirer
	control  *ftpConn
	replies  *bufio.Reader
	// host is the only host that a data connection may reach.
	host     string
	address  string
	progress func()
}

// ftpConn is a connection that ends with its context.
type ftpConn struct {
	net.Conn
	stop func() bool
}

// Close closes the connection and stops the watch on the context.
func (c *ftpConn) Close() error {
	c.stop()
	return c.Conn.Close()
}

// fetchFTP makes one attempt at a download from a catalog address over
// anonymous FTP in passive mode. A path that ends in "/" gives the listing.
func (a *HTTPAcquirer) fetchFTP(ctx context.Context, target *url.URL, progress func()) (body []byte, finalURL string, err error) {
	address := urlWithoutSecrets(target)
	port := target.Port()
	if port == "" {
		port = "21"
	}
	control, err := a.dialFTP(ctx, net.JoinHostPort(target.Hostname(), port))
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = control.Close() }()
	progress()
	session := &ftpSession{
		acquirer: a, control: control, replies: bufio.NewReaderSize(control, maxFTPLineBytes),
		host: target.Hostname(), address: address, progress: progress,
	}
	if a.FTPDialContext == nil {
		// The name can stand for several servers; stay with this one.
		if session.host, _, err = net.SplitHostPort(control.RemoteAddr().String()); err != nil {
			return nil, "", err
		}
	}
	if body, err = session.download(ctx, target.Path); err != nil {
		return nil, "", err
	}
	return body, address, nil
}

func (a *HTTPAcquirer) dialFTP(ctx context.Context, address string) (*ftpConn, error) {
	dial := a.FTPDialContext
	if dial == nil {
		dial = (&net.Dialer{}).DialContext
	}
	conn, err := dial(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}
	if conn == nil {
		return nil, errors.New("sidereon: FTPDialContext returned no connection")
	}
	return &ftpConn{Conn: conn, stop: context.AfterFunc(ctx, func() { _ = conn.Close() })}, nil
}

func (s *ftpSession) download(ctx context.Context, path string) ([]byte, error) {
	code, _, err := s.reply()
	if err != nil {
		return nil, err
	}
	if code/100 != 2 {
		return nil, s.refusal(code)
	}
	if err := s.login(); err != nil {
		return nil, err
	}
	verb, representation := "RETR ", "TYPE I"
	if strings.HasSuffix(path, "/") {
		verb, representation = "LIST ", "TYPE A"
	}
	if err := s.expectDone(representation); err != nil {
		return nil, err
	}
	port, err := s.passive()
	if err != nil {
		return nil, err
	}
	data, err := s.acquirer.dialFTP(ctx, net.JoinHostPort(s.host, strconv.Itoa(port)))
	if err != nil {
		return nil, err
	}
	defer func() { _ = data.Close() }()
	s.progress()
	code, _, err = s.command(verb + path)
	if err == nil && code/100 == 2 {
		// Some servers send a 2xx before the 1xx that starts the transfer.
		code, _, err = s.reply()
	}
	if err != nil {
		return nil, err
	}
	if code == ftpFileUnavailable {
		return nil, &HTTPStatusError{Status: http.StatusNotFound, URL: s.address}
	}
	if code/100 != 1 {
		return nil, s.refusal(code)
	}
	body, err := readBounded(progressReader{reader: data, progress: s.progress}, s.acquirer.MaxArchiveBytes, "archive")
	if err != nil {
		return nil, err
	}
	// Only the reply after the data says that the file is complete.
	if code, _, err = s.reply(); err != nil {
		return nil, err
	}
	if code/100 != 2 {
		return nil, s.refusal(code)
	}
	s.quit()
	return body, nil
}

func (s *ftpSession) login() error {
	code, _, err := s.command("USER anonymous")
	if err == nil && code/100 == 3 {
		code, _, err = s.command("PASS anonymous@")
	}
	if err != nil {
		return err
	}
	if code/100 != 2 {
		return s.refusal(code)
	}
	return nil
}

// passive asks for the port of the data connection. The host in the reply is
// ignored. PASV is for IPv4 alone; a server that refuses it is asked with EPSV.
func (s *ftpSession) passive() (int, error) {
	remote, isTCP := s.control.RemoteAddr().(*net.TCPAddr)
	if !isTCP || remote.IP.To4() != nil {
		code, text, err := s.command("PASV")
		if err != nil {
			return 0, err
		}
		if code == 227 {
			return ftpPassivePort(text)
		}
	}
	code, text, err := s.command("EPSV")
	if err != nil {
		return 0, err
	}
	if code != 229 {
		return 0, s.refusal(code)
	}
	return ftpExtendedPassivePort(text)
}

// quit takes leave without waiting for an answer.
func (s *ftpSession) quit() {
	if s.control.SetWriteDeadline(time.Now().Add(time.Second)) == nil {
		_, _ = io.WriteString(s.control, "QUIT\r\n")
	}
}

func (s *ftpSession) expectDone(line string) error {
	code, _, err := s.command(line)
	if err != nil {
		return err
	}
	if code/100 != 2 {
		return s.refusal(code)
	}
	return nil
}

func (s *ftpSession) refusal(code int) error {
	return &FTPReplyError{Code: code, URL: s.address}
}

func (s *ftpSession) command(line string) (int, string, error) {
	if _, err := io.WriteString(s.control, line+"\r\n"); err != nil {
		return 0, "", err
	}
	return s.reply()
}

// reply reads one reply, which can have several lines.
func (s *ftpSession) reply() (int, string, error) {
	line, err := s.line()
	if err != nil {
		return 0, "", err
	}
	code, err := strconv.Atoi(line[:min(3, len(line))])
	if err != nil || code < 100 || code > 599 || len(line) > 3 && line[3] != ' ' && line[3] != '-' {
		return 0, "", errors.New("sidereon: malformed FTP reply")
	}
	if len(line) == 3 || line[3] == ' ' {
		return code, line, nil
	}
	text, last := line, line[:3]
	for {
		if line, err = s.line(); err != nil {
			return 0, "", err
		}
		if len(text)+len(line) > maxFTPReplyBytes {
			return 0, "", errors.New("sidereon: the FTP reply is too long")
		}
		text += "\n" + line
		if line == last || strings.HasPrefix(line, last+" ") {
			return code, text, nil
		}
	}
}

func (s *ftpSession) line() (string, error) {
	line, err := s.replies.ReadSlice('\n')
	if errors.Is(err, bufio.ErrBufferFull) {
		return "", errors.New("sidereon: the FTP reply line is too long")
	}
	if errors.Is(err, io.EOF) {
		return "", io.ErrUnexpectedEOF
	}
	if err != nil {
		return "", err
	}
	s.progress()
	return strings.TrimRight(string(line), "\r\n"), nil
}

var ftpPassiveReply = regexp.MustCompile(`\d+,\d+,\d+,\d+,(\d+),(\d+)`)

func ftpPassivePort(text string) (int, error) {
	if match := ftpPassiveReply.FindStringSubmatch(text); match != nil {
		high, highErr := strconv.ParseUint(match[1], 10, 8)
		low, lowErr := strconv.ParseUint(match[2], 10, 8)
		if port := int(high)<<8 | int(low); highErr == nil && lowErr == nil && port != 0 {
			return port, nil
		}
	}
	return 0, errors.New("sidereon: the FTP server named no port for the data")
}

func ftpExtendedPassivePort(text string) (int, error) {
	_, text, _ = strings.Cut(text, "(")
	text, _, closed := strings.Cut(text, ")")
	if closed && text != "" {
		fields := strings.Split(text, text[:1])
		if len(fields) == 5 && fields[1] == "" && fields[2] == "" && fields[4] == "" {
			if port, err := strconv.ParseUint(fields[3], 10, 16); err == nil && port != 0 {
				return int(port), nil
			}
		}
	}
	return 0, errors.New("sidereon: the FTP server named no port for the data")
}
