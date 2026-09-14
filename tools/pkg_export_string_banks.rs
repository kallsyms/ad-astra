//! Copy to tiger-pkg/examples/ and run with that crate's existing dependencies.
//! Exports D1 TTK string-container rows and their English data for offline RE.
use std::{env, fs, path::PathBuf};
use tiger_pkg::{package::PackagePlatform, DestinyVersion, GameVersion, PackageManager, TagHash};

fn main() -> anyhow::Result<()> {
    let args: Vec<_> = env::args().collect();
    anyhow::ensure!(
        args.len() == 3,
        "usage: pkg_export_string_banks PACKAGES OUTPUT_DIR"
    );
    let manager = PackageManager::new(
        &args[1],
        GameVersion::Destiny(DestinyVersion::DestinyTheTakenKing),
        Some(PackagePlatform::PS3),
    )?;
    let out = PathBuf::from(&args[2]);
    fs::create_dir_all(&out)?;
    for (tag, _) in manager.get_all_by_reference(0x8080035a) {
        let data = manager.read_tag(tag)?;
        anyhow::ensure!(data.len() >= 16, "short string container {tag:?}");
        let english = u32::from_be_bytes(data[12..16].try_into()?);
        let english_data = match manager.read_tag(TagHash(english)) {
            Ok(data) => data,
            Err(err) => {
                eprintln!("skip {tag:?}: English tag {english:08x}: {err}");
                continue;
            }
        };
        fs::write(out.join(format!("{:08x}_container.bin", tag.0)), &data)?;
        fs::write(out.join(format!("{english:08x}_english.bin")), english_data)?;
        println!("{:08x} {english:08x}", tag.0);
    }
    Ok(())
}
