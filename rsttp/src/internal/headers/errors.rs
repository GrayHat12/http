use std::fmt;

// Define our error types. These may be customized for our error handling cases.
// Now we will be able to write our own errors, defer to an underlying error
// implementation, or do something in between.
#[derive(Debug)]
pub enum ErrHeader {
    ErrMalformedFieldLine,
    ErrMalformedFieldName,
    ErrMalformedFieldTokn,
}

impl fmt::Display for ErrHeader {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        match *self {
            ErrHeader::ErrMalformedFieldLine => write!(f, "malformed field line"),
            ErrHeader::ErrMalformedFieldName => write!(f, "malformed field name"),
            ErrHeader::ErrMalformedFieldTokn => write!(f, "malformed field tokn"),
        }
    }
}
