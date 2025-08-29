use std::{
    env,
    net::{Shutdown, TcpListener, TcpStream},
    thread::sleep,
    time,
};

mod internal;
mod utils;
use log::{error, info};
use tokio::task::JoinHandle;

use crate::internal::request;

fn setup_logging() {
    env::set_var("RUST_LOG", "debug");
    env_logger::init();
}

async fn handle_connection<'connection>(mut stream: TcpStream) {
    match stream.peer_addr() {
        Ok(addr) => {
            info!("accepted connection {:}", addr);
            match request::request_from_reader(&mut stream) {
                Err(err) => {
                    error!("Failed http read {:}", err);
                }
                Ok(request) => {
                    info!("HTTP Read {:}: {:}", addr, request);
                }
            }
        }
        Err(err) => {
            error!("failed getting peer address, rejecting connection {:}", err);
            let _ = stream.shutdown(Shutdown::Both);
            return;
        }
    }
}

#[tokio::main]
async fn main() {
    setup_logging();

    let listener_result = TcpListener::bind("0.0.0.0:42069");
    match listener_result {
        Ok(listener) => match listener.local_addr() {
            Ok(addr) => {
                info!("Listener started on {:}", addr);
                let mut connections: Vec<JoinHandle<()>> = vec![];
                for stream in listener.incoming() {
                    match stream {
                        Ok(stream) => {
                            connections.push(tokio::spawn(handle_connection(stream)));
                            info!("incoming connection");
                        }
                        Err(err) => {
                            error!("failed establising a connection {:}", err);
                        }
                    }
                }
                for handle in connections {
                    if !handle.is_finished() {
                        handle.abort();
                    }
                }
            }
            Err(err) => {
                error!("Something went wrong, don't have a local address {:}", err);
            }
        },
        Err(err) => {
            error!("failed setting up tcp listener {:}", err)
        }
    }
}
