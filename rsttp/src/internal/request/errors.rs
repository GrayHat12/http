use crate::internal::headers::errors::ErrHeader;
use std::fmt::{self};
use std::io::Error;

#[allow(dead_code)]
#[derive(Debug)]
pub enum ErrRequestLine {
    ErrMalformedRequestLine,
    ErrUnsupportedHTTPVersion,
    ErrIncompleteStartLine,
    ErrRequestInErrorState,
}

pub enum ErrRequest {
    Request(ErrRequestLine),
    Header(ErrHeader),
    Error(Error),
}

impl fmt::Display for ErrRequest {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            ErrRequest::Request(err_request_line) => err_request_line.fmt(f),
            ErrRequest::Header(err_header) => err_header.fmt(f),
            ErrRequest::Error(io_error) => io_error.fmt(f),
        }
    }
}

impl fmt::Display for ErrRequestLine {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        match *self {
            ErrRequestLine::ErrMalformedRequestLine => write!(f, "malformed request line"),
            ErrRequestLine::ErrUnsupportedHTTPVersion => write!(f, "unsupported http version"),
            ErrRequestLine::ErrIncompleteStartLine => write!(f, "incomplete start line"),
            ErrRequestLine::ErrRequestInErrorState => write!(f, "request in error state"),
        }
    }
}
