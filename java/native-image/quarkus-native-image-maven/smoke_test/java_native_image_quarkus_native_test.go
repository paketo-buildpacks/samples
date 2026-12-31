package native_image_test

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/paketo-buildpacks/samples/tests"

	"github.com/paketo-buildpacks/occam"
	"github.com/sclevine/spec"
	"github.com/sclevine/spec/report"

	. "github.com/onsi/gomega"
	. "github.com/paketo-buildpacks/occam/matchers"
)

var builders tests.BuilderFlags

func init() {
	flag.Var(&builders, "name", "the name a builder to test with")
}

func TestJNIQuarkus(t *testing.T) {
	Expect := NewWithT(t).Expect

	Expect(len(builders)).NotTo(Equal(0))

	SetDefaultEventuallyTimeout(60 * time.Second)

	suite := spec.New("JavaNativeImage - Quarkus", spec.Parallel(), spec.Report(report.Terminal{}))
	for _, builder := range builders {
		suite(fmt.Sprintf("Quarkus with %s builder", builder), testQuarkusWithBuilder(builder), spec.Sequential())
	}
	suite.Run(t)
}

func testQuarkusWithBuilder(builder string) func(*testing.T, spec.G, spec.S) {
	return func(t *testing.T, context spec.G, it spec.S) {
		var (
			Expect     = NewWithT(t).Expect
			Eventually = NewWithT(t).Eventually

			pack   occam.Pack
			docker occam.Docker
		)

		it.Before(func() {
			pack = occam.NewPack().WithVerbose().WithNoColor()
			docker = occam.NewDocker()

			// The tiny run image is not the builder's default, so pre-pull it (the build
			// below runs with --pull-policy never) when running on the Resolute builder.
			if !strings.Contains(builder, "jammy") {
				Expect(docker.Pull.Execute("paketobuildpacks/ubuntu-resolute-run-tiny:latest")).To(Succeed())
			}
		})

		context("detects a Java Native Image app", func() {
			var (
				image     occam.Image
				container occam.Container

				name   string
				source string
			)

			it.Before(func() {
				var err error
				name, err = occam.RandomName()
				Expect(err).NotTo(HaveOccurred())
			})

			it.After(func() {
				Expect(docker.Container.Remove.Execute(container.ID)).To(Succeed())
				Expect(docker.Volume.Remove.Execute(occam.CacheVolumeNames(name))).To(Succeed())
				Expect(docker.Image.Remove.Execute(image.ID)).To(Succeed())
				Expect(os.RemoveAll(source)).To(Succeed())
			})

			context("uses simple Quarkus app", func() {
				it("builds successfully", func() {
					var err error
					source, err = occam.Source(filepath.Join("../"))
					Expect(err).NotTo(HaveOccurred())

					var logs fmt.Stringer
					build := pack.Build.
						WithPullPolicy("never").
						WithEnv(map[string]string{
							"BP_JVM_VERSION":                       "25",
							"BP_NATIVE_IMAGE":                      "true",
							"BP_MAVEN_BUILD_ARGUMENTS":             "-Dquarkus.native.enabled=true -Dquarkus.native.sources-only=true -Dmaven.test.skip=true package",
							"BP_MAVEN_BUILT_ARTIFACT":              "target/native-sources",
							"BP_NATIVE_IMAGE_BUILD_ARGUMENTS_FILE": "native-sources/native-image.args",
							"BP_NATIVE_IMAGE_BUILT_ARTIFACT":       "native-sources/getting-started-*-runner.jar",
						}).
						WithBuilder(builder).
						WithSBOMOutputDir(os.Getenv("SBOM_OUTPUT_DIR")).
						WithGID("123")
					// The Ubuntu Resolute builder's default run image is the full `run`
					// variant; native images should run on the tiny run image, so opt into
					// it explicitly here (matching the sample's README and pom.xml).
					if !strings.Contains(builder, "jammy") {
						build = build.WithRunImage("paketobuildpacks/ubuntu-resolute-run-tiny:latest")
					}
					image, logs, err = build.Execute(name, source)
					Expect(err).ToNot(HaveOccurred(), logs.String)

					Expect(logs).To(ContainLines(ContainSubstring("Paketo Buildpack for BellSoft Liberica")))
					Expect(logs).To(ContainLines(ContainSubstring("Paketo Buildpack for Maven")))
					Expect(logs).To(ContainLines(ContainSubstring("Paketo Buildpack for Executable JAR")))
					Expect(logs).To(ContainLines(ContainSubstring("Paketo Buildpack for Native Image")))

					container, err = docker.Container.Run.
						WithEnv(map[string]string{"PORT": "8080"}).
						WithPublish("8080").
						Execute(image.ID)
					Expect(err).NotTo(HaveOccurred())

					Eventually(container).Should(BeAvailable())

					Eventually(container).Should(Serve(ContainSubstring("hello")).OnPort(8080).WithEndpoint("/hello"))
				})
			})
		})
	}
}
