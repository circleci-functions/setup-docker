package imagebuild

const (
	buildkitVersion    = "v0.35.2@sha256:806a47f64ca083ba5729962932a9a5221cce2caf09948e20e671161835091f0c"      // renovate-digest: datasource=docker depName=moby/buildkit
	binfmtVersion      = "qemu-v10.2.3@sha256:400a4873b838d1b89194d982c45e5fb3cda4593fbfd7e08a02e76b03b21166f0" // renovate-digest: datasource=docker depName=tonistiigi/binfmt
	sbomScannerVersion = "1.13.0@sha256:a190379321cf51fba8c284a1834555b55e7bf58d577d574db23370461defc430"       // renovate-digest: datasource=docker depName=docker/buildkit-syft-scanner

	buildkitImage    = "moby/buildkit:" + buildkitVersion
	binfmtImage      = "tonistiigi/binfmt:" + binfmtVersion
	sbomScannerImage = "docker/buildkit-syft-scanner:" + sbomScannerVersion
)

// --call=check needs buildx 0.15; images such as cimg/base:stable ship an older one.
const minBuildxVersion = "0.15.0"
