use std::collections::{hash_map::Iter, HashMap};

use crate::{internal::headers::errors::ErrHeader, utils};
pub mod errors;

pub struct HeaderItem {
    pub key: String,
    pub value: String,
}

pub struct Headers {
    headers: HashMap<String, String>,
}

pub struct HeaderIterator<'iterator> {
    iterator: Iter<'iterator, String, String>,
}

const CRNR: [u8; 2] = [b'\r', b'\n'];

#[allow(dead_code)]
impl<'header> Headers {
    pub fn new() -> Self {
        let headers: HashMap<String, String> = HashMap::new();
        return Self { headers };
    }

    pub fn has(&self, name: String) -> bool {
        self.headers.contains_key(&name.to_lowercase())
    }

    pub fn get(&self, name: &String) -> Option<String> {
        match self.headers.get(&name.to_lowercase()) {
            Some(v) => Some(v.to_owned()),
            None => None,
        }
    }

    pub fn set(&mut self, mut item: HeaderItem) {
        match self.get(&item.key) {
            Some(val) => {
                item.value = format!("{},{}", val, item.value);
            }
            _ => {}
        }
        self.headers.insert(item.key.to_lowercase(), item.value);
    }

    pub fn delete(&mut self, name: String) -> Option<String> {
        self.headers.remove(&name.to_lowercase())
    }

    pub fn iterate(&'header self) -> HeaderIterator<'header> {
        let iterator = self.headers.iter();
        return HeaderIterator { iterator };
    }

    pub fn get_custom<T>(&self, name: String, parser: fn(String) -> Option<T>) -> Option<T> {
        match self.get(&name) {
            Some(value) => parser(value),
            None => None,
        }
    }

    pub fn parse(&mut self, data: &[u8]) -> (usize, bool, Option<ErrHeader>) {
        let mut read = 0;
        let mut done = false;
        loop {
            let end = utils::find_subsequence(&data[read..], &CRNR);
            match end {
                Some(val) => {
                    // EMPTY HEADER
                    if val == 0 {
                        done = true;
                        read += CRNR.len();
                        break;
                    }

                    match parse_header(&data[read..read + val]) {
                        Err(e) => {
                            return (read, false, Some(e));
                        }
                        Ok(header_item) => {
                            read += val + CRNR.len();
                            self.set(header_item);
                        }
                    }
                }
                None => {
                    break;
                }
            }
        }
        return (read, done, None);
    }
}

impl<'iterator> Iterator for HeaderIterator<'iterator> {
    type Item = HeaderItem;

    fn next(&mut self) -> Option<Self::Item> {
        return self.iterator.next().map(|item| HeaderItem {
            key: item.0.to_owned(),
            value: item.1.to_owned(),
        });
    }
}

fn is_token(data: &[u8]) -> bool {
    for ch in data.iter() {
        let mut found = false;
        if (*ch >= b'A' && *ch <= b'Z')
            || (*ch >= b'a' && *ch <= b'z')
            || (*ch >= b'0' && *ch <= b'9')
        {
            found = true;
        }
        if [
            b'#', b'$', b'%', b'&', b'\'', b'*', b'+', b'-', b'.', b'^', b'_', b'`', b'|', b'~',
        ]
        .contains(ch)
        {
            found = true;
        }
        if !found {
            return false;
        }
    }
    return true;
}

fn parse_header(field_line: &'_ [u8]) -> Result<HeaderItem, ErrHeader> {
    let mut parts: [&[u8]; 2] = [&[], &[]];
    let mut size: usize = 0;
    for (index, part) in field_line.splitn(2, |v| *v == b':').enumerate() {
        size += 1;
        if index > 1 {
            break;
        }
        parts[index] = part;
    }
    if size != 2 {
        return Err(ErrHeader::ErrMalformedFieldLine);
    }
    let key = parts[0];
    let value = parts[1].trim_ascii();
    if key.ends_with(&[b' ']) {
        return Err(ErrHeader::ErrMalformedFieldName);
    }
    if !is_token(key) {
        return Err(ErrHeader::ErrMalformedFieldTokn);
    }
    let header_item = HeaderItem {
        key: String::from_utf8_lossy(key).to_string(),
        value: String::from_utf8_lossy(value).to_string(),
    };

    return Ok(header_item);
}
