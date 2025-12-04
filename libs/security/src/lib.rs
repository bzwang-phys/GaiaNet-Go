use hmac::{Hmac, Mac};
use sha2::Sha256;
use hex;
use std::ffi::{CString, CStr};
use std::os::raw::{c_char, c_int};

type HmacSha256 = Hmac<Sha256>;

/// 内部HMAC签名函数（不暴露给FFI）
fn sign_hmac(msg: &str, secret_key: &str) -> Result<String, String> {
    let mut mac = HmacSha256::new_from_slice(secret_key.as_bytes())
        .map_err(|e| format!("Hmac error: {}", e))?;
    mac.update(msg.as_bytes());
    let result = mac.finalize().into_bytes();
    Ok(hex::encode(result))
}

fn verify_hmac(msg: &str, sig: &str, secret_key: &str) -> bool {
    match sign_hmac(msg, secret_key) {
        Ok(expected) => expected == sig,
        Err(_) => false,
    }
}
fn parse_and_verify_packet(data: &str, secret_key: &str) -> Result<String, String> {
    let mut parts = data.splitn(2, '|');
    let sig = parts.next().ok_or("Invalid packet format")?;
    let cmd = parts.next().ok_or("Invalid packet format")?;
    if !verify_hmac(cmd, sig, secret_key) {
        return Err("Invalid HMAC".to_string());
    }
    Ok(cmd.to_string())
}


#[no_mangle]
pub extern "C" fn is_allowed_ip(ip: *const c_char) -> c_int {
    let ip = unsafe { CStr::from_ptr(ip).to_str().unwrap_or_default() };
    let flag = ip.starts_with("10.147.20.") || ip.starts_with("127.0.0.1");
    flag as c_int
}

/// 生成带HMAC签名的数据包（C接口）
///
/// - `cmd_str` 和 `secret_key` 必须是有效的以0结尾的C字符串
/// - 返回值需要用 `free_string` 释放
#[no_mangle]
pub extern "C" fn sig_with_hmac(cmd_str: *const c_char, secret_key: *const c_char) -> *mut c_char {
    // 安全转换：不消费原始指针，仅借用
    let cmd_str = unsafe { CStr::from_ptr(cmd_str) }.to_str().unwrap_or_default();
    let secret_key = unsafe { CStr::from_ptr(secret_key) }.to_str().unwrap_or_default();

    match sign_hmac(cmd_str, secret_key) {
        Ok(sig) => {
            let result = format!("{}|{}", sig, cmd_str);
            CString::new(result).unwrap_or_default().into_raw() // 转移所有权给调用方
        },
        Err(e) => CString::new(e).unwrap_or_default().into_raw()
    }
}


/// 验证并解析带HMAC签名的数据包（C接口）
///
/// - `data_receive` 和 `secret_key` 必须是有效的以0结尾的C字符串
/// - 返回值需要用 `free_string` 释放
/// - 如果验证失败，返回错误信息字符串（包含Invalid）
/// - 如果验证成功，返回解析后的命令字符串
#[no_mangle]
pub extern "C" fn get_hmac_from_packet(data_receive: *const c_char, secret_key: *const c_char) -> *mut c_char {
    let data_receive = unsafe { CStr::from_ptr(data_receive) }.to_str().unwrap_or_default();
    let secret_key = unsafe { CStr::from_ptr(secret_key) }.to_str().unwrap_or_default();

    match parse_and_verify_packet(data_receive, secret_key) {
        Ok(cmd) => CString::new(cmd).unwrap_or_default().into_raw(),
        Err(e) => CString::new(e).unwrap_or_default().into_raw()
    } //Return the error string message if verification fails
}

/// 释放由Rust分配的字符串内存
#[no_mangle]
pub extern "C" fn free_string(s: *mut c_char) {
    if !s.is_null() {
        unsafe { let _ = CString::from_raw(s); }; // 显式释放
    }
}