use std::env;
use std::path::{Path, PathBuf};
use std::process::Command;

#[tauri::command]
fn mg_core(args: Vec<String>) -> Result<String, String> {
    let root = find_project_root().ok_or_else(|| "Project root was not found".to_string())?;
    let core = find_mg_core(&root).ok_or_else(|| "mg-core was not found".to_string())?;

    let output = Command::new(core)
        .current_dir(&root)
        .args(args)
        .output()
        .map_err(|error| format!("could not run mg-core: {error}"))?;

    if output.status.success() {
        String::from_utf8(output.stdout).map_err(|error| error.to_string())
    } else {
        let stderr = String::from_utf8_lossy(&output.stderr).trim().to_string();
        let stdout = String::from_utf8_lossy(&output.stdout).trim().to_string();
        Err(if stderr.is_empty() { stdout } else { stderr })
    }
}

fn main() {
    tauri::Builder::default()
        .invoke_handler(tauri::generate_handler![mg_core])
        .run(tauri::generate_context!())
        .expect("error while running MonkeeGames");
}

fn find_project_root() -> Option<PathBuf> {
    if let Ok(value) = env::var("MONKEEGAMES_ROOT") {
        let path = PathBuf::from(value);
        if is_project_root(&path) {
            return Some(path);
        }
    }

    if let Ok(current) = env::current_dir() {
        if let Some(root) = walk_up(&current) {
            return Some(root);
        }
    }

    if let Ok(exe) = env::current_exe() {
        if let Some(parent) = exe.parent() {
            if let Some(root) = walk_up(parent) {
                return Some(root);
            }
        }
    }

    None
}

fn walk_up(start: &Path) -> Option<PathBuf> {
    for candidate in start.ancestors() {
        if is_project_root(candidate) {
            return Some(candidate.to_path_buf());
        }
    }
    None
}

fn is_project_root(path: &Path) -> bool {
    path.join("config/settings.json").is_file()
        && (path.join("config/games.json").is_file() || path.join("config/games.example.json").is_file())
}

fn find_mg_core(root: &Path) -> Option<PathBuf> {
    let binary = if cfg!(windows) { "mg-core.exe" } else { "mg-core" };
    let candidates = [
        root.join("tools").join(binary),
        root.join(binary),
        env::current_exe().ok()?.parent()?.join(binary),
        env::current_exe().ok()?.parent()?.join("tools").join(binary),
    ];

    candidates.into_iter().find(|path| path.is_file())
}
