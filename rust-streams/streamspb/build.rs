use std::io::Result;

fn main() -> Result<()> {
    // Compile protobuf files
    tonic_build::configure()
        .build_server(true)
        .build_client(true)
        .compile(
            &[
                "../proto/api.proto",
                "../proto/common.proto", 
                "../proto/events.proto"
            ],
            &["../proto"],
        )?;
    Ok(())
}