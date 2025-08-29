use core::fmt;
use std::{cmp::min, io::Read};

use crate::{
    internal::{
        headers::{self, Headers},
        request::errors::ErrRequest,
        request::errors::ErrRequestLine,
    },
    utils,
};

mod errors;

const SEPARATOR: [u8; 2] = [b'\r', b'\n'];

enum ParserState {
    StateInit,
    StateFiln,
    StateBody,
    StateDone,
    StateErrr,
}

pub struct RequestLine {
    http_version: String,
    request_target: String,
    method: String,
}

pub struct Request {
    request_line: RequestLine,
    headers: headers::Headers,
    body: Vec<u8>,
    state: ParserState,
}

impl fmt::Display for RequestLine {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(
            f,
            "Method: \"{:}\" Target: \"{:}\" Version: \"{:}\"",
            self.method, self.request_target, self.http_version
        )
    }
}

impl<'request> Request {
    pub fn new() -> Self {
        return Self {
            request_line: RequestLine {
                http_version: String::new(),
                request_target: String::new(),
                method: String::new(),
            },
            headers: Headers::new(),
            body: Vec::new(),
            state: ParserState::StateInit,
        };
    }

    fn parse(&mut self, data: &'request [u8]) -> Result<usize, ErrRequest> {
        let mut read: usize = 0;
        // debug!("calling parse with {:}", String::from_utf8_lossy(data));
        'outer: loop {
            let current_data = &data[read..];
            match self.state {
                ParserState::StateErrr => {
                    return Err(ErrRequest::Request(ErrRequestLine::ErrRequestInErrorState));
                }
                ParserState::StateInit => {
                    let (rl, n, err) = parse_request_line(current_data);
                    match err {
                        None => {}
                        Some(e) => {
                            self.state = ParserState::StateErrr;
                            return Err(e);
                        }
                    }
                    if n == 0 {
                        break 'outer;
                    }
                    read += n;
                    match rl {
                        None => {
                            break 'outer; // should never happen, should be handled with n==0 check
                        }
                        Some(rqline) => {
                            self.request_line = rqline;
                        }
                    }
                    self.state = ParserState::StateFiln;
                }
                ParserState::StateFiln => {
                    let (n, done, err) = self.headers.parse(current_data);

                    match err {
                        None => {}
                        Some(e) => {
                            self.state = ParserState::StateErrr;
                            return Err(ErrRequest::Header(e));
                        }
                    }

                    if n == 0 {
                        break 'outer;
                    }

                    read += n;

                    if done {
                        self.state = ParserState::StateBody;
                    }
                }
                ParserState::StateBody => {
                    match self.headers.get_custom("content-length".to_string(), |v| {
                        match v.parse::<usize>() {
                            Ok(val) => Some(val),
                            Err(_) => None,
                        }
                    }) {
                        None => {
                            self.state = ParserState::StateDone;
                            break;
                        }
                        Some(length) => {
                            let remaining = min(length - self.body.len(), current_data.len());
                            for byte in &current_data[..remaining] {
                                self.body.push(*byte);
                            }
                            read += remaining;

                            if self.body.len() == length {
                                self.state = ParserState::StateDone;
                            }

                            break 'outer;
                        }
                    }
                }
                ParserState::StateDone => {
                    break 'outer;
                }
            }
        }
        return Ok(read);
    }

    fn done(&self) -> bool {
        match self.state {
            ParserState::StateDone => true,
            _ => false,
        }
    }

    fn error(&self) -> bool {
        match self.state {
            ParserState::StateErrr => true,
            _ => false,
        }
    }
}

impl fmt::Display for Request {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        let mut header_string = "Headers: ".to_string();
        for header in self.headers.iterate() {
            header_string += &format!("\n- {:}: {:}", header.key, header.value);
        }
        let body_string = String::from_utf8_lossy(&self.body).to_string();
        write!(
            f,
            "Request: \n# {:}\n# {:}\n# {:}\n======================================",
            self.request_line.to_string(),
            header_string,
            format!("Body: \n- {:}", body_string)
        )
    }
}

impl fmt::Display for ParserState {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            ParserState::StateInit => write!(f, "Initialized"),
            ParserState::StateFiln => write!(f, "FieldLine"),
            ParserState::StateBody => write!(f, "Body"),
            ParserState::StateDone => write!(f, "Done"),
            ParserState::StateErrr => write!(f, "Error"),
        }
    }
}

fn parse_request_line(b: &[u8]) -> (Option<RequestLine>, usize, Option<ErrRequest>) {
    // debug!(
    //     "called parse_request_line with {:}",
    //     String::from_utf8_lossy(b)
    // );
    match utils::find_subsequence(b, &SEPARATOR) {
        None => {
            // debug!("returning None,0,None");
            return (None, 0, None);
        }
        Some(index) => {
            let read = index + SEPARATOR.len();
            let start_line = &b[..index];

            let mut parts: Vec<&[u8]> = Vec::new();
            for part in start_line.split(|p| p.eq(&b' ')) {
                parts.push(part);
            }
            if parts.len() != 3 {
                // debug!("ErrMalformedRequestLine");
                return (
                    None,
                    read,
                    Some(ErrRequest::Request(ErrRequestLine::ErrMalformedRequestLine)),
                );
            }

            let mut http_parts: Vec<&[u8]> = Vec::new();
            for part in parts[2].split(|p| p.eq(&b'/')) {
                http_parts.push(part);
            }
            if http_parts.len() != 2
                || !http_parts[0].eq(&[b'H', b'T', b'T', b'P'])
                || !http_parts[1].eq(&[b'1', b'.', b'1'])
            {
                // debug!("ErrUnsupportedHTTPVersion");
                return (
                    None,
                    read,
                    Some(ErrRequest::Request(
                        ErrRequestLine::ErrUnsupportedHTTPVersion,
                    )),
                );
            }

            let rl = RequestLine {
                method: String::from_utf8_lossy(parts[0]).to_string(),
                request_target: String::from_utf8_lossy(parts[1]).to_string(),
                http_version: String::from_utf8_lossy(http_parts[1]).to_string(),
            };

            // debug!("returning {:}", rl);
            return (Some(rl), read, None);
        }
    }
}

pub fn request_from_reader(reader: &mut impl Read) -> Result<Request, ErrRequest> {
    let mut request = Request::new();

    let mut buf: [u8; 1024] = [0; 1024];
    let mut buf_len: usize = 0;
    while !request.done() && !request.error() {
        match reader.read(&mut buf[..]) {
            Err(e) => {
                return Err(ErrRequest::Error(e));
            }
            Ok(n) => {
                // debug!("read {:} state {:}", n, request.state);
                buf_len += n;

                match request.parse(&buf[..buf_len]) {
                    Err(e) => return Err(e),
                    Ok(read_n) => {
                        // debug!("read_n {:}", read_n);
                        buf.copy_within(read_n..buf_len, 0);
                        buf_len -= read_n;
                    }
                }
            }
        }
    }
    return Ok(request);
}
