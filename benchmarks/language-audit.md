# Blind review of the language benchmarks

Three fresh AI reviewers split the [107 checkouts](languages.txt) into
groups of 36, 36 and 35. Each project had one reviewer. They read guides
and traced claims to files, code, manifests and tests before the first
Guidekeeper run. They sampled larger manuals. They didn't build the
projects, run their code or test external services.

The project links open the exact revisions reviewed. Each bullet links
to a claim and gives the evidence for a discrepancy. Some claims are
outside the default scan, including many in contributor guides. An
entry without a bullet means the sample yielded no confirmed discrepancy.
Repeated copies of the same claim in Humanizer, Kingfisher and React Router count once.
The two AFNetworking examples describe different requests.

We recorded the review in `5fdf555` before scanning. The labels
below show the [comparison](../VALIDATION.md#real-projects-for-every-grammar).
Guidekeeper reported 12 claims and missed 83 in the files it read.
Another 54 were outside the default scan. A match requires the same
problem at the cited location. A missing private document in Modular
counts as a match, though we could only verify the public checkout.

## [trailheadapps/apex-recipes](https://github.com/trailheadapps/apex-recipes/tree/40e9e72def61f4c29d12448a16769aff3c3e48a7)

Verified scratch definition, Apex_Recipes permission set, data plans, setup script, ESLint config, npm scripts in package.json, .husky/pre-commit and bin/generate-apex-docs.sh.

- **Matched** [README.md:200](https://github.com/trailheadapps/apex-recipes/blob/40e9e72def61f4c29d12448a16769aff3c3e48a7/README.md#L200) — The repository includes a linked .eslintignore file for LWC lint exclusions. No .eslintignore at the root. eslint.config.js:6-10 selects `**/lwc/**/*.js`.

## [arduino-libraries/Servo](https://github.com/arduino-libraries/Servo/tree/440b319ec11ea2664df8ce201c271c935de28a2d)

Checked README workflow badges, docs/api.md signatures and PWM behavior against src/Servo.h and src/avr/Servo.cpp, and docs/readme.md examples and Mega timer count against examples/ and src/avr/ServoTimers.h.

- **Missed** [docs/api.md:170](https://github.com/arduino-libraries/Servo/blob/440b319ec11ea2664df8ce201c271c935de28a2d/docs/api.md#L170) — Detaching all servos restores PWM on pins 9 and 10. src/avr/Servo.cpp:128-129 puts Timer1 in normal mode. Lines 255-261 call finISR after the last detach, but its Arduino branch at 204-207 explicitly does nothing to reset the timer.
- **Missed** [docs/readme.md:6](https://github.com/arduino-libraries/Servo/blob/440b319ec11ea2664df8ce201c271c935de28a2d/docs/readme.md#L6) — The Mega starts disabling PWM on pins 11 and 12 at 12 motors. src/Servo.h:95 and src/avr/Servo.cpp:42 allocate 12 channels per timer. src/avr/ServoTimers.h:39 starts with Timer5, then Timer1 at index 12 (the 13th motor), contradicting the 12-to-23 range.

## [bash-it/bash-it](https://github.com/bash-it/bash-it/tree/362e8027430b21a3478964f66902e85b2a522c0e)

Compared CLAUDE.md loading order, component locations and BATS commands with bash_it.sh, scripts/reloader.bash, lib/helpers.bash and test/run. Checked docs/README.md installation script and workflow.

- **Missed** [CLAUDE.md:105](https://github.com/bash-it/bash-it/blob/362e8027430b21a3478964f66902e85b2a522c0e/CLAUDE.md#L105) — The standard enabled-component symlink is {type}/enabled/{name}.{type}.bash. lib/helpers.bash:1144-1148 creates priority-prefixed symlinks in the global enabled/ directory. scripts/reloader.bash:33-37 explicitly calls per-type enabled directories legacy.

## [bats-core/bats-core](https://github.com/bats-core/bats-core/tree/5b252c171df0478e620ee30035c4bd1c347fbfad)

README, docs/CONTRIBUTING and docs/source installation, Docker and test instructions checked against bin/bats, libexec/bats-core/bats, bats-exec-test, install.sh, Dockerfile and test/.

## [nvm-sh/nvm](https://github.com/nvm-sh/nvm/tree/bf07ca57ce61b1b82aefeb0fa3c64d36c2eb9c7e)

README installer and version, CONTRIBUTING and AGENTS commands, helper names, CI files and suites checked against nvm.sh, install.sh, nvm-exec, Makefile, package.json, test/ and .github/workflows/.

- **Missed** [AGENTS.md:113](https://github.com/nvm-sh/nvm/blob/bf07ca57ce61b1b82aefeb0fa3c64d36c2eb9c7e/AGENTS.md#L113) — nvm_get_latest() takes the latest version from a list. nvm.sh:156-171 resolves the redirect from latest.nvm.sh via curl or wget. It takes no version list.
- **Missed** [AGENTS.md:120](https://github.com/nvm-sh/nvm/blob/bf07ca57ce61b1b82aefeb0fa3c64d36c2eb9c7e/AGENTS.md#L120) — nvm_checksum() is the checksum verification wrapper. No nvm_checksum function exists. nvm.sh:3425-3437,4507 uses nvm_compare_checksum and nvm_compute_checksum.
- **Missed** [AGENTS.md:129](https://github.com/nvm-sh/nvm/blob/bf07ca57ce61b1b82aefeb0fa3c64d36c2eb9c7e/AGENTS.md#L129) — nvm_prepend_path() prepends to PATH. No such function exists. nvm.sh:1864,4814 uses nvm_change_path.
- **Missed** [AGENTS.md:135](https://github.com/nvm-sh/nvm/blob/bf07ca57ce61b1b82aefeb0fa3c64d36c2eb9c7e/AGENTS.md#L135) — nvm_supports_source_options() is a shell compatibility helper. Neither nvm.sh nor install.sh defines or refers to nvm_supports_source_options.
- **Missed** [AGENTS.md:152](https://github.com/nvm-sh/nvm/blob/bf07ca57ce61b1b82aefeb0fa3c64d36c2eb9c7e/AGENTS.md#L152) — nvm_alias() creates or lists aliases. nvm.sh:2241-2281 expects a specific alias and reads its file. nvm_make_alias at nvm.sh:2140,7499 creates aliases.
- **Missed** [AGENTS.md:154](https://github.com/nvm-sh/nvm/blob/bf07ca57ce61b1b82aefeb0fa3c64d36c2eb9c7e/AGENTS.md#L154) — nvm_unalias() removes aliases. The nvm unalias subcommand is implemented inline at nvm.sh:7512 onward. No nvm_unalias function exists.
- **Missed** [AGENTS.md:319](https://github.com/nvm-sh/nvm/blob/bf07ca57ce61b1b82aefeb0fa3c64d36c2eb9c7e/AGENTS.md#L319) — Travis CI is configured in .travis.yml. No .travis.yml exists at the pinned revision. The shell test workflows are under .github/workflows/.

## [openembedded/meta-openembedded](https://github.com/openembedded/meta-openembedded/tree/05bc2d66d5f3b3dd1121b299bbc596dea2a47e73)

Checked README layer guidance against all ten meta-*/README.md and conf/layer.conf files, plus AGENTS.md layer and recipe examples including meta-python/recipes-devtools/python/python3-posix-ipc_1.3.2.bb.

## [Cyan4973/xxHash](https://github.com/Cyan4973/xxHash/tree/2ec67caeb18ec15ae60c0853174331089acddfc0)

Checked README header modes and build options, AGENTS.md test dependencies, regeneration and line mapping, and doc/README.md file links against Makefile, build/amalgamate.sh, lib/xxh_modes.h and doc/.

## [DaveGamble/cJSON](https://github.com/DaveGamble/cJSON/tree/6d9f2443ab071f86e5d9b43025a40929ec41c46c)

Compared README CMake switches, make targets, API names and parser limits with CMakeLists.txt, Makefile, cJSON.h and cJSON.c. Checked contributor Unity setup in tests/CMakeLists.txt.

- **Missed** [README.md:562](https://github.com/DaveGamble/cJSON/blob/6d9f2443ab071f86e5d9b43025a40929ec41c46c/README.md#L562) — Floating-point literals have a maximum length of 63 characters. cJSON.c:325-378 scans the entire numeric token, allocates number_string_length + 1 and passes it to strtod without a 63-character limit.

## [zserge/jsmn](https://github.com/zserge/jsmn/tree/25647e692c7906b96ffd2b05ca54c097948e879c)

Checked token enum, error names, parser calls, header macros and string offsets against jsmn.h and example/simple.c.

- **Missed** [README.md:139](https://github.com/zserge/jsmn/blob/25647e692c7906b96ffd2b05ca54c097948e879c/README.md#L139) — The string token end points to the symbol before the final quote. jsmn.h:206-216 sets end to parser->pos at the closing quote, an exclusive bound. example/simple.c:16-17 uses end minus start as the length.

## [DapperLib/Dapper](https://github.com/DapperLib/Dapper/tree/4fbac39298f927d0f621eda85110b70e33cd2dfb)

Checked Readme.md benchmark and test paths, docs/readme.md Query and AsList example, default buffering and provider behavior against Dapper/SqlMapper.cs, Dapper/FeatureSupport.cs and the benchmark project.

- **Outside** [Readme.md:160](https://github.com/DapperLib/Dapper/blob/4fbac39298f927d0f621eda85110b70e33cd2dfb/Readme.md#L160) — The benchmark command selects net8.0. benchmarks/Dapper.Tests.Performance/Dapper.Tests.Performance.csproj:6 targets only net472 and net10.0.
- **Outside** [Readme.md:466](https://github.com/DapperLib/Dapper/blob/4fbac39298f927d0f621eda85110b70e33cd2dfb/Readme.md#L466) — Dapper has no database-specific implementation details. Dapper/FeatureSupport.cs:20-25 selects special array handling for NpgsqlConnection and ClickHouseConnection. Dapper/SqlMapper.cs:539-545 also handles SQL Server types explicitly.

## [Humanizr/Humanizer](https://github.com/Humanizr/Humanizer/tree/5e6ccbdd2236e395e5d87230779ddd4b1ab6f46c)

README APIs, AGENTS, CLAUDE and ARCHITECTURE checked against Humanizer.slnx, tests/Humanizer.Tests/Humanizer.Tests.csproj, analyzer projects, src/Humanizer/Humanizer.csproj and Locales/.

- **Missed** [CLAUDE.md:45](https://github.com/Humanizr/Humanizer/blob/5e6ccbdd2236e395e5d87230779ddd4b1ab6f46c/CLAUDE.md#L45) — The main library target list omits net11.0. src/Humanizer/Humanizer.csproj:3 targets net11.0 in addition to the four listed frameworks.
- **Missed** [CLAUDE.md:46](https://github.com/Humanizr/Humanizer/blob/5e6ccbdd2236e395e5d87230779ddd4b1ab6f46c/CLAUDE.md#L46), [ARCHITECTURE.md:73](https://github.com/Humanizr/Humanizer/blob/5e6ccbdd2236e395e5d87230779ddd4b1ab6f46c/ARCHITECTURE.md#L73) — Locales contains 65 YAML locale definitions. src/Humanizer/Locales/ has 102 .yml files included via src/Humanizer/Humanizer.csproj:19.
- **Missed** [CLAUDE.md:58](https://github.com/Humanizr/Humanizer/blob/5e6ccbdd2236e395e5d87230779ddd4b1ab6f46c/CLAUDE.md#L58) — Implementation plans live at docs/plans/. No root docs/ or docs/plans/ directory exists in the checkout.

## [serilog/serilog](https://github.com/serilog/serilog/tree/f951c20cbccf2154eb09920437bd95e8b37f75c0)

Checked README project paths, contributor build instructions and PUBLISHING.md test and release steps against Build.ps1, RunPerfTests.ps1, .github/workflows and src and test directories.

- **Outside** [CONTRIBUTING.md:44](https://github.com/serilog/serilog/blob/f951c20cbccf2154eb09920437bd95e8b37f75c0/CONTRIBUTING.md#L44) — Unix and macOS contributors can run build.sh for the build and tests. No build.sh exists. Build.ps1:161-167 runs both steps and .github/workflows/ci.yml:41 invokes it.

## [OpenZeppelin/cairo-contracts](https://github.com/OpenZeppelin/cairo-contracts/tree/bba6a71b15b2cd9b9a215b145aa49af8a6043a45)

README dependency version, ERC20 exports/initializer/mint, AGENTS links and CONTRIBUTING build, test, lint and macro commands checked against Scarb.toml, packages/token/src/erc20.cairo, packages/token/src/erc20/erc20.cairo and .github/workflows/test*.yml.

## [capnproto/capnproto](https://github.com/capnproto/capnproto/tree/b1dd448f0d1df967b8381e1976d8592876c706db)

Verified V2 development status via c++/CMakeLists.txt, RPC files in c++/src/capnp/, and the README image in doc/images/. The root README offers no build commands.

## [iden3/circomlib](https://github.com/iden3/circomlib/tree/27beb980c5e97e3dcac5d02816dc0cf4a398bc1f)

Checked the README folder overview against circuits/, doc/*.monopic, test/ and package.json test metadata.

- **Missed** [README.md:16](https://github.com/iden3/circomlib/blob/27beb980c5e97e3dcac5d02816dc0cf4a398bc1f/README.md#L16) — Refers to the template directory as `circuit`. There is no circuit/ directory. The tracked directory is circuits/, including circuits/README.md, as the overview itself says on line 12.

## [clojure/data.json](https://github.com/clojure/data.json/tree/94463ffb54482427fd9b31f264b06bff6dcfd557)

README Maven coordinates, stream and transformation examples checked against pom.xml and src/main/clojure/clojure/data/json.clj.

- **Missed** [README.md:78](https://github.com/clojure/data.json/blob/94463ffb54482427fd9b31f264b06bff6dcfd557/README.md#L78) — The write-str example uppercases keyword keys using #(.toUpperCase %). src/main/clojure/clojure/data/json.clj:657-662 passes raw keys :a and :b to key-fn. Clojure keywords have no toUpperCase method. Call name first.
- **Missed** [README.md:113](https://github.com/clojure/data.json/blob/94463ffb54482427fd9b31f264b06bff6dcfd557/README.md#L113) — Writing reverses the read callback order and calls value-fn before key-fn. src/main/clojure/clojure/data/json.clj:658-659 evaluates key-fn first, then calls value-fn with the original key.

## [cpm-cmake/CPM.cmake](https://github.com/cpm-cmake/CPM.cmake/tree/01678cfe175eab53143640429fdaa57c3c621cc6)

Checked README shorthand syntax, minimum CMake version, local packages, version handling and CONTRIBUTING.md unit and integration commands against cmake/CPM.cmake, cmake/testing.cmake and mise.toml.

- **Missed** [README.md:159](https://github.com/cpm-cmake/CPM.cmake/blob/01678cfe175eab53143640429fdaa57c3c621cc6/README.md#L159) — Recursive dependency handling guarantees all dependencies meet the minimum required version. cmake/CPM.cmake:388-403 warns if the existing version is too low and marks it already added, then lines 765-769 return without upgrading. README.md:168 gives a counterexample.

## [sharplispers/ironclad](https://github.com/sharplispers/ironclad/tree/27a0ed6f8ede6383c4526ffcd8b0f2b86daf9dc3)

README.org installation, version, ASDF tests and subsystems, package nickname, feature flag and example exports checked against NEWS, ironclad.asd and src/package.lisp.

## [catchorg/Catch2](https://github.com/catchorg/Catch2/tree/9c7ea64c7c322ad7c4b6c0f493c0cfd1567d0a63)

Checked README includes, available example files, CMake flags and contributing presets against src/catch2, examples/, CMakeLists.txt and CMakePresets.json. Excluded links to explicitly planned examples as missing-file findings.

- **Missed** [docs/list-of-examples.md:26](https://github.com/catchorg/Catch2/blob/9c7ea64c7c322ad7c4b6c0f493c0cfd1567d0a63/docs/list-of-examples.md#L26) — The planned no-throw assertion example names the assertion REQUIRE_NO_THROW. src/catch2/catch_test_macros.hpp:139 defines REQUIRE_NOTHROW. There is no REQUIRE_NO_THROW macro in src/.
- **Matched** [docs/release-notes.md:2055](https://github.com/catchorg/Catch2/blob/9c7ea64c7c322ad7c4b6c0f493c0cfd1567d0a63/docs/release-notes.md#L2055) — A link to build-system integration details targets build-systems.md#top. docs/build-systems.md does not exist. Current CMake integration documentation is docs/cmake-integration.md.

## [fmtlib/fmt](https://github.com/fmtlib/fmt/tree/3c181ab82609f552097c3b2eabab3a3fa8067fb7)

README examples, CONTRIBUTING, doc/api.md header inventory and doc/get-started.md CMake module, Android and manual build instructions checked against include/fmt/, support/Android.mk, src/format.cc and CMakeLists.txt.

## [gabime/spdlog](https://github.com/gabime/spdlog/tree/c8143c8df9ba3c3034be0e8f7b0a48409d1914d1)

Checked README install, rate limiting, async queue, environment, callback and global logger examples against CMakeLists.txt and include/spdlog headers.

- **Missed** [README.md:280](https://github.com/gabime/spdlog/blob/c8143c8df9ba3c3034be0e8f7b0a48409d1914d1/README.md#L280) — The example calls logger1.warn and logger2.warn directly on basic_logger_mt results. include/spdlog/sinks/basic_file_sink.h:48 returns std::shared_ptr<logger>, requiring ->warn on lines 280–281. Line 278 also lacks a terminating semicolon.
- **Missed** [README.md:291](https://github.com/gabime/spdlog/blob/c8143c8df9ba3c3034be0e8f7b0a48409d1914d1/README.md#L291) — The callback example says the lambda is called each time something is logged. README.md:297 sets the callback sink threshold to err. include/spdlog/logger-inl.h:137 checks sink->should_log, so the info message on line 302 will be skipped.

## [kemalcr/kemal](https://github.com/kemalcr/kemal/tree/e9833bf866d8ec78c42573ddd325233ade017239)

README quick start, port, route responses, QUERY, 405 and exception settings and contributor commands checked against shard.yml, src/kemal.cr, src/kemal/{config,dsl,route,route_handler,exception_handler}.cr and spec/.

- **Missed** [README.md:152](https://github.com/kemalcr/kemal/blob/e9833bf866d8ec78c42573ddd325233ade017239/README.md#L152) — REST routes can return hashes directly as JSON. src/kemal/route.cr:13-15 replaces non-String handler results with an empty string. src/kemal/route_handler.cr:330-336 prints that string. The quick start correctly calls .to_json.

## [NVIDIA/cuda-samples](https://github.com/NVIDIA/cuda-samples/tree/0ec046d5e99d7214cc8e9fbac2cc1e66f3019878)

Checked README CMake version, architecture and install arguments, toolchains and test switches against CMakeLists.txt, cmake/InstallSamples.cmake and run_tests.py.

- **Missed** [README.md:301](https://github.com/NVIDIA/cuda-samples/blob/0ec046d5e99d7214cc8e9fbac2cc1e66f3019878/README.md#L301) — The Linux x86_64 release install example puts samples under build/bin/x64/linux/release. cmake/InstallSamples.cmake:22-24 and 89 use the lowercased processor name directly, so x86_64 stays x86_64.
- **Missed** [README.md:369](https://github.com/NVIDIA/cuda-samples/blob/0ec046d5e99d7214cc8e9fbac2cc1e66f3019878/README.md#L369) — The test script does not currently use --args. run_tests.py:264 and 279 pass args.args into the runner and lines 103-104 append these arguments to the command.

## [vibe-d/vibe.d](https://github.com/vibe-d/vibe.d/tree/3f9c7e70ec220b6286df96d0769e4e0f6f5bc594)

Compared README hello app imports, HTTP server and DUB layout with source/vibe/vibe.d, examples/http_server/source/app.d, dub.sdl and http/dub.sdl. Checked workflow and contributor test references.

## [dart-lang/collection](https://github.com/dart-lang/collection/tree/96afcc2fce622ea7e75053af5b73f8db07491bc4)

Verified README utility and equality examples plus contribution test instructions against lib/src/equality.dart, test/equality_test.dart, pubspec.yaml and .github/workflows/ci.yml.

- **Missed** [README.md:33](https://github.com/dart-lang/collection/blob/96afcc2fce622ea7e75053af5b73f8db07491bc4/README.md#L33) — The MapEquality example passes two positional arguments. lib/src/equality.dart:315-319 accepts only named keys and values arguments. test/equality_test.dart:132 uses the named values argument.
- **Outside** [CONTRIBUTING.md:27](https://github.com/dart-lang/collection/blob/96afcc2fce622ea7e75053af5b73f8db07491bc4/CONTRIBUTING.md#L27) — The presubmit command is pub run build_runner test. pubspec.yaml:14-16 declares no build_runner. .github/workflows/ci.yml:58-65 runs dart test for VM, Chrome and Wasm.

## [dart-lang/http](https://github.com/dart-lang/http/tree/3dff6d3baae03f091b9ca615fc281d12fd4efbfd)

Compared the 13 README packages with pkgs/*/pubspec.yaml and the badge with .github/workflows/dart.yml. Checked contributor header references against LICENSE and pkgs/http/lib/http.dart.

- **Outside** [CONTRIBUTING.md:32](https://github.com/dart-lang/http/blob/3dff6d3baae03f091b9ca615fc281d12fd4efbfd/CONTRIBUTING.md#L32) — The repository-wide header template directs readers to an AUTHORS file. No AUTHORS file exists at the repository root or in pkgs/http/. The sole file is pkgs/http2/AUTHORS, specific to that package.

## [felangel/bloc](https://github.com/felangel/bloc/tree/57a02264a155b6146deffbce7c0f19a4d8b2bbb5)

Verified README package list and counter examples in packages/bloc/example/main.dart and examples/. Checked contributor setup and CI instructions against pubspec.yaml and .github/workflows/main.yaml.

- **Outside** [CONTRIBUTING.md:72](https://github.com/felangel/bloc/blob/57a02264a155b6146deffbce7c0f19a4d8b2bbb5/CONTRIBUTING.md#L72) — Lines 72-76 direct contributors to folder lists in examples-flutter, examples-web and examples-pure steps. .github/workflows/main.yaml:155-159,337-367 uses path filters and example matrices in angular_dart_example_checks and flutter_example_checks. None of the three named steps or folder lists exist.

## [elixir-ecto/ecto](https://github.com/elixir-ecto/ecto/tree/da0ad4b0d897befc2d9a6cc41317d270d0d0e92e)

README setup, schema field defaults, query builder examples, Repo.all and test locations checked against mix.exs, lib/ecto/{repo,query,schema}.ex, test/ and integration_test/.

## [elixir-plug/plug](https://github.com/elixir-plug/plug/tree/41d2f0f9b4e73d63f1186f5eebac1cd81d8e91a9)

README adapters, router dispatch, connection, response/test examples and module list checked against mix.exs and lib/plug/{conn,router,test}.ex and lib/plug/.

## [michalmuskala/jason](https://github.com/michalmuskala/jason/tree/4ede42858eb19f80ec9e863aab52df466eab8608)

Checked package version, encode!/decode!, encoder derivation, list encoding, fragment creation and benchmark aliases against mix.exs, lib/{jason,encoder,encode,fragment}.ex and bench/mix.exs.

## [ninenines/cowboy](https://github.com/ninenines/cowboy/tree/58363252df392d3b24fd680c01fd2994828a599f)

Compared AGENTS module inventory and guide references with src/, test/req_SUITE.erl and doc/src/guide/. Checked build, test, analysis and docs commands across README, contributor and agent guides against Makefile and erlang.mk.

- **Missed** [AGENTS.md:9](https://github.com/ninenines/cowboy/blob/58363252df392d3b24fd680c01fd2994828a599f/AGENTS.md#L9) — `make proper` runs property tests. erlang.mk:4094-4098 defines this target only if proper appears in DEPS or TEST_DEPS. Makefile:18-29 declares neither dependency list with proper.
- **Missed** [AGENTS.md:10](https://github.com/ninenines/cowboy/blob/58363252df392d3b24fd680c01fd2994828a599f/AGENTS.md#L10) — `make dialyzer` runs static analysis. erlang.mk:3561-3570 defines the target dialyze and invokes dialyzer as the executable. No dialyzer target exists. CONTRIBUTING.asciidoc:213 uses make dialyze.

## [grame-cncm/faustlibraries](https://github.com/grame-cncm/faustlibraries/tree/b3b9cea5bd3de1b133f9113e08e214f1b6f781a8)

Checked AGENTS.md make target names and sample test/reference paths against Makefile, scripts/ and tests/. Verified README installation, build, site output and publication settings against doc/Makefile, doc/mkdocs.yml and .github/workflows/docs.yml.

- **Missed** [README.md:20](https://github.com/grame-cncm/faustlibraries/blob/b3b9cea5bd3de1b133f9113e08e214f1b6f781a8/README.md#L20) — The command under “To generate all these files” is make install. doc/Makefile:96-101 only installs Python packages. Lines 40-43 define the build target for generating the site.

## [jorgebucaran/fisher](https://github.com/jorgebucaran/fisher/tree/65805abcdc4d73294b1cf6c5700576b017c6121a)

Compared README bootstrap, version pins, listing, uninstall alias, fish_plugins sync, exit statuses, custom install directory and events against functions/fisher.fish.

## [fsprojects/FSharp.Data](https://github.com/fsprojects/FSharp.Data/tree/639c9c37cb80b9a94b2957b110fa6c3607dde7ce)

Checked AGENTS.md build targets, tests, docs/library and tutorials against build/build.fs and sources, plus CONTRIBUTING.md provider layout.

- **Outside** [CONTRIBUTING.md:83](https://github.com/fsprojects/FSharp.Data/blob/639c9c37cb80b9a94b2957b110fa6c3607dde7ce/CONTRIBUTING.md#L83) — Shared runtime sources are in Common and Library subdirectories. No such subdirectories under src. src/FSharp.Data.Runtime.Utilities/FSharp.Data.Runtime.Utilities.fsproj:14-23 lists shared files directly in its project root.
- **Outside** [CONTRIBUTING.md:86](https://github.com/fsprojects/FSharp.Data/blob/639c9c37cb80b9a94b2957b110fa6c3607dde7ce/CONTRIBUTING.md#L86) — Shared design-time helpers are in Providers folders of two design-time projects. There is one src/FSharp.Data.DesignTime project. src/FSharp.Data.DesignTime/FSharp.Data.DesignTime.fsproj:14-23 references SDK files and CommonProviderImplementation instead.
- **Outside** [CONTRIBUTING.md:88](https://github.com/fsprojects/FSharp.Data/blob/639c9c37cb80b9a94b2957b110fa6c3607dde7ce/CONTRIBUTING.md#L88) — The type inference file is StructureInference.fs. src/FSharp.Data.Runtime.Utilities/FSharp.Data.Runtime.Utilities.fsproj:22 includes StructuralInference.fs. No StructureInference.fs exists.
- **Outside** [CONTRIBUTING.md:94](https://github.com/fsprojects/FSharp.Data/blob/639c9c37cb80b9a94b2957b110fa6c3607dde7ce/CONTRIBUTING.md#L94) — JsonRuntime.fs contains the JSON parser and is the only JSON runtime component. src/FSharp.Data.Json.Core/JsonValue.fs:243 defines JsonParser. src/FSharp.Data.Json.Core/FSharp.Data.Json.Core.fsproj:14-20 compiles these separately.

## [bitbrain/beehave](https://github.com/bitbrain/beehave/tree/fe589153fa780a3f88989578ceb5f539afffb7c2)

README setup, manual blackboard and leaf examples, selector, sequence and monitor behavior checked against addons/beehave/{plugin.cfg,blackboard.gd,nodes/,metrics/}.

- **Missed** [docs/manual/selector.md:7](https://github.com/bitbrain/beehave/blob/fe589153fa780a3f88989578ceb5f539afffb7c2/docs/manual/selector.md#L7) — Selector processes all children each tick even while one is RUNNING. addons/beehave/nodes/composites/selector.gd:22,56-66 skips earlier children and returns immediately on RUNNING.
- **Missed** [docs/manual/sequence.md:9](https://github.com/bitbrain/beehave/blob/fe589153fa780a3f88989578ceb5f539afffb7c2/docs/manual/sequence.md#L9) — Sequence processes all children each tick even while one is RUNNING. addons/beehave/nodes/composites/sequence.gd:19-20,59-69 skips prior successes and returns immediately on RUNNING.
- **Missed** [docs/manual/performance.md:11](https://github.com/bitbrain/beehave/blob/fe589153fa780a3f88989578ceb5f539afffb7c2/docs/manual/performance.md#L11) — The per-tree metric is beehave/tree_id-process_time. addons/beehave/nodes/beehave_tree.gd:122-124 names it beehave [microseconds]/process_time_<actor>-<instance_id>.
- **Missed** [docs/manual/performance.md:12](https://github.com/bitbrain/beehave/blob/fe589153fa780a3f88989578ceb5f539afffb7c2/docs/manual/performance.md#L12) — The total_trees and total_enabled_trees metrics count all scene trees and active trees. addons/beehave/nodes/beehave_tree.gd:71-83,130-132 registers only trees with custom_monitor enabled. addons/beehave/metrics/beehave_global_metrics.gd:32-40 counts registered trees only.

## [gleam-lang/stdlib](https://github.com/gleam-lang/stdlib/tree/38bd7a182af93976a206361a4bb752e9fa7e9427)

Verified README package major version in gleam.toml and io.println signature and Erlang/JavaScript bindings in src/gleam/io.gleam. Checked test targets in .github/workflows/ci.yml.

## [ashima/webgl-noise](https://github.com/ashima/webgl-noise/tree/6abed1e77ed1e18b181627c35f688eb30c9fe75e)

README and src/README noise families, self-contained GLSL functions, duplicate helpers and license checked against src/*.glsl and LICENSE.

## [go-chi/cors](https://github.com/go-chi/cors/tree/28a71e8bd43f390472e68844f07da0b4110af2df)

README go get path, Handler signature, origin wildcards, request callback, options and OPTIONS handling checked against go.mod and cors.go.

## [go-logr/logr](https://github.com/go-logr/logr/tree/8284b55b13c0567732372e8f11d312654bb7ec77)

Checked README Logger and slog interoperability, context adapters, attributes and benchmark instructions against logr.go, slogr.go, slogsink.go, context_slog.go and benchmark/.

- **Missed** [README.md:160](https://github.com/go-logr/logr/blob/8284b55b13c0567732372e8f11d312654bb7ec77/README.md#L160) — The interoperability section calls the sink interface logr.Sink, also at line 177. logr.go:213 and 426 use and declare LogSink. There is no exported Sink type.
- **Missed** [README.md:206](https://github.com/go-logr/logr/blob/8284b55b13c0567732372e8f11d312654bb7ec77/README.md#L206) — The slog adapter advice refers to slog.Valuer, repeated on line 208. The interface is slog.LogValuer as identified at README.md:171. slogr_test.go:62-64 implements LogValue() slog.Value.

## [google/uuid](https://github.com/google/uuid/tree/2d3c2a9cc518326daf99a383f07c4d3c44317e4d)

Checked README install path and 16-byte UUID representation against go.mod and uuid.go, DCE helpers in dce.go and contributor release tooling in .github/release-please.yml.

## [graphql-compose/graphql-compose-examples](https://github.com/graphql-compose/graphql-compose-examples/tree/8677f359f35a70d4a52c42b07cc30931ba78208f)

README seed/dev, port, user schema and linked examples checked against package.json, config.ts, index.ts and examples/.

- **Matched** [README.md:46](https://github.com/graphql-compose/graphql-compose-examples/blob/8677f359f35a70d4a52c42b07cc30931ba78208f/README.md#L46) — The User for Relay schema is available in examples/userForRelay. examples/userForRelay is absent. examples/ contains aws, elasticsearch, mongooseDiscriminators, northwind and user. No examples import composeWithRelay.

## [jenkinsci/job-dsl-plugin](https://github.com/jenkinsci/job-dsl-plugin/tree/f2bd7ab6f0a6568bea49c2a432de1893f441d8f8)

Checked CONTRIBUTING.md Maven modules and API viewer npm command in pom.xml and job-dsl-plugin/package.json. Sampled docs/ DSL commands and architecture against job-dsl-core and job-dsl-plugin loaders.

- **Missed** [docs/Jenkins-Job-DSL-Architecture.md:11](https://github.com/jenkinsci/job-dsl-plugin/blob/f2bd7ab6f0a6568bea49c2a432de1893f441d8f8/docs/Jenkins-Job-DSL-Architecture.md#L11) — GroovyScriptEngine executes DSL scripts. job-dsl-core/src/main/groovy/javaposse/jobdsl/dsl/AbstractDslScriptLoader.groovy:51,101-108,133-138 constructs a GroovyShell, parses with it and calls script.run().

## [hhvm/hsl](https://github.com/hhvm/hsl/tree/fd98852f3f9255ca2ad9577c2a1b2f747ece8a12)

Checked README repository status and licensing, contributor scope and build inputs against src/, tests/, dune, minitest.sh and LICENSE.

- **Missed** [README.md:18](https://github.com/hhvm/hsl/blob/fd98852f3f9255ca2ad9577c2a1b2f747ece8a12/README.md#L18) — The repository currently contains only tests. src/vec/combine.php:25 and 52 implement concat and zip. dune:1-7 identifies src as the library input and separates tests.

## [drpaneas/hareboy](https://github.com/drpaneas/hareboy/tree/c5150633a0672a4715a33d36edd08e4ee70f1c64)

Verified usage, argument parsing, SDL2 dependency and every documented control in main.ha:12,52-65,141-163. Checked the six README images in docs/gifs/.

## [HaxeFlixel/flixel](https://github.com/HaxeFlixel/flixel/tree/3fda242e6e988f3a55144eddaceda447b0251ef3)

Checked both README files, contribution guide, license, image and issue template links, CI workflow name, and OpenFL dependency against .github/workflows/main.yml and haxelib.json.

- **Outside** [.github/README_TR.md:9](https://github.com/HaxeFlixel/flixel/blob/3fda242e6e988f3a55144eddaceda447b0251ef3/.github/README_TR.md#L9) — The license badge points to LICENSE.md relative to the Turkish README. The target .github/LICENSE.md is absent. LICENSE.md is in the repository root.

## [terraform-aws-modules/terraform-aws-vpc](https://github.com/terraform-aws-modules/terraform-aws-vpc/tree/de96717ffa9ef9315ea14687055c0d53f85db5c6)

README variables, outputs, provider requirements, examples and NAT counts checked against variables.tf, outputs.tf, versions.tf, examples/ and main.tf. Inspected docs/UPGRADE links.

- **Missed** [README.md:91](https://github.com/terraform-aws-modules/terraform-aws-vpc/blob/de96717ffa9ef9315ea14687055c0d53f85db5c6/README.md#L91) — The default number of NAT gateways is the maximum length of the four listed private subnet lists. main.tf:2-16 includes public subnets and IPv6 prefix counts. main.tf:1203,1232 use that maximum for default NAT gateway count.

## [microsoft/DirectXTK](https://github.com/microsoft/DirectXTK/tree/4b9cc47668a2a441850327d123c57e9858e60814)

README header inventory, tool commands, XAudio and ARM build claims, shader compiler and Durango presets checked against Inc/, MakeSpriteFont/CommandLineParser.cs, XWBTool/xwbtool.cpp, Src/Shaders/, *.vcxproj, CMakeLists.txt and CMakePresets.json.

## [google/gson](https://github.com/google/gson/tree/e44a74aa314719656369f5f6773fe0d358f8a8cd)

Verified README compatibility, JPMS module and optional dependencies, Android API level, build JDK and disableJdkUnsafe against pom.xml, gson/src/main/java/module-info.java and com/google/gson/GsonBuilder.java. Checked local links and ProGuard anchor.

## [junit-team/junit4](https://github.com/junit-team/junit4/tree/890f3c972647de378f25e7271d8fbbd9d3456b79)

Compared README CI badge and contributor Maven wrapper, JDK properties, and restricted source paths against .github/workflows/main.yml, pom.xml, mvnw and src/.

- **Outside** [CONTRIBUTING.md:49](https://github.com/junit-team/junit4/blob/890f3c972647de378f25e7271d8fbbd9d3456b79/CONTRIBUTING.md#L49) — The legacy framework test directory is test/java/junit/tests/framework. That path is absent. The directory is src/test/java/junit/tests/framework.
- **Outside** [CONTRIBUTING.md:50](https://github.com/junit-team/junit4/blob/890f3c972647de378f25e7271d8fbbd9d3456b79/CONTRIBUTING.md#L50) — The legacy extensions test directory is test/java/junit/tests/extensions. That path is absent. The directory is src/test/java/junit/tests/extensions.

## [square/javapoet](https://github.com/square/javapoet/tree/b9017a9503b76e11b4ad4c1a9f050e2d29112cb0)

Checked README dependency coordinates and HelloWorld builder calls against pom.xml and src/main/java/com/squareup/javapoet/{JavaFile,MethodSpec,TypeSpec}.java. Verified the contributor Maven verify phase and checkstyle.xml.

## [chalk/chalk](https://github.com/chalk/chalk/tree/96a79b9fd859b1d0b9e2d2a6ea53803262f22a7f)

readme.md installation, ESM exports, style chains, color conversion and FORCE_COLOR behavior plus contributing.md links checked against package.json, source/index.js and source/vendor/supports-color/index.js.

## [sindresorhus/p-limit](https://github.com/sindresorhus/p-limit/tree/a8a6fbec4e0e866d6d779b10889bb4f5567e70eb)

readme.md and recipes.md import, limitFunction, map, count, mutable concurrency and queue clearing examples checked against package.json and index.js.

## [sindresorhus/p-map](https://github.com/sindresorhus/p-map/tree/0efc93a561d6b6953153eca1b610d3cf3488a95d)

Compared readme.md exports, keyed and settled variants, concurrency and backpressure defaults, ordering, skip/stop behavior and signal handling with package.json and index.js.

## [JuliaIO/JSON.jl](https://github.com/JuliaIO/JSON.jl/tree/9f9118912e754dd321a8ed187d5ca5766ad805b2)

Checked README and docs/src reading and writing examples for parse!, typed and untyped defaults, file and IO methods, allownan and pretty indentation against src/parse.jl, src/lazy.jl, src/write.jl and tests.

## [Kotlin/kotlinx.serialization](https://github.com/Kotlin/kotlinx.serialization/tree/99172ab9ff063e16466226bbeb9a5d00703bbf41)

Checked README release coordinates, generated example, contributor Knit tasks, build flags and protobuf setup against gradle.properties, gradle/libs.versions.toml, guide/example/, buildSrc/ and formats/protobuf/.

- **Missed** [docs/building.md:17](https://github.com/Kotlin/kotlinx.serialization/blob/99172ab9ff063e16466226bbeb9a5d00703bbf41/docs/building.md#L17) — The suggested code generation task for the Protobuf tests is ./gradlew generateTestProto. formats/protobuf/proto-test-model/build.gradle.kts:20-24 configures testProto under sourceSets.main, not test. formats/protobuf/build.gradle.kts:28-31 consumes that module from jvmTest. Generating the test source set misses the model inputs.

## [square/kotlinpoet](https://github.com/square/kotlinpoet/tree/8d0b4530f7b628cad9f454be1ffc84126a00c24b)

README, docs/index and API builder snippets, docs/contributing links and release instructions checked against FileSpec.kt, TypeSpec.kt, FunSpec.kt, settings.gradle.kts and .github/workflows/release.yml.

- **Outside** [RELEASING.md:12](https://github.com/square/kotlinpoet/blob/8d0b4530f7b628cad9f454be1ffc84126a00c24b/RELEASING.md#L12) — The tag workflow creates a GitHub release. .github/workflows/release.yml:16-57 has one job. It publishes Gradle artifacts, generates docs and deploys gh-pages. No step creates a GitHub release.

## [square/moshi](https://github.com/square/moshi/tree/fda59acd68a0fc884c16f659fcaa899d67d3e7ec)

README reflection, codegen, dependencies, CONTRIBUTING Gradle build/format and release commands compared with settings.gradle.kts, build.gradle.kts, Moshi.kt, moshi-kotlin-codegen/ and .github/workflows/release.yml.

- **Missed** [README.md:1094](https://github.com/square/moshi/blob/fda59acd68a0fc884c16f659fcaa899d67d3e7ec/README.md#L1094) — Kotlin code generation can be enabled with either kapt or KSP. moshi-kotlin-codegen/src/main/java/com/squareup/moshi/kotlin/codegen/ksp/JsonClassSymbolProcessorProvider.kt:43-44 registers a KSP provider. No kapt annotation processor exists in the module. moshi-kotlin-codegen/build.gradle.kts:32-36 configures KSP.
- **Outside** [releasing.md:25](https://github.com/square/moshi/blob/fda59acd68a0fc884c16f659fcaa899d67d3e7ec/releasing.md#L25) — The version update command replaces the current README dependency versions. The sed pattern only permits digits and periods before the closing quote. README.md:1071,1106,1137 all use 2.0.0-alpha.1, which does not match.

## [rxi/json.lua](https://github.com/rxi/json.lua/tree/dbf4b2dd2eb7c23be2773c89eb059dadd6436f94)

Verified README require, encode/decode examples, invalid input errors, null and compact output behavior against json.lua. Checked LICENSE and benchmark scripts in bench/.

## [Sleitnick/RbxUtil](https://github.com/Sleitnick/RbxUtil/tree/5437776752daaeb2f6e43b23c03be2ee5af71a56)

Compared all README dependencies with modules/*/wally.toml, checked docs/intro.md API examples and docs/ts.md npm package against signal, table-util and quaternion sources.

- **Missed** [README.md:10](https://github.com/Sleitnick/RbxUtil/blob/5437776752daaeb2f6e43b23c03be2ee5af71a56/README.md#L10) — The generated component dependency lists sleitnick/component@2.4.9. modules/component/wally.toml:4 declares 2.4.10. build_readme.py:32-47 builds the dependency string from that manifest.

## [matlab2tikz/matlab2tikz](https://github.com/matlab2tikz/matlab2tikz/tree/806c97d99f87f8a1e99a7c54e853c25c82aac301)

Checked README installation path, cleanfigure, filename argument and TeX fragment behavior against src/cleanfigure.m and src/matlab2tikz.m. Confirmed contributor link target test/README.md.

## [modular/mojo](https://github.com/modular/mojo/tree/342bd6a4bd90a073b1a384f6185b900ac8d52858)

README and contributor layout, root AGENTS/CLAUDE Bazel, benchmark and Pixi commands, docs/README, Mojo stdlib and MAX Python guides checked against BUILD.bazel files, Mojo/pixi.toml, bazel/lint/, max/kernels/, max/python/ and workflows. Identical root CLAUDE claims grouped with AGENTS.

- **Missed** [README.md:57](https://github.com/modular/mojo/blob/342bd6a4bd90a073b1a384f6185b900ac8d52858/README.md#L57) — The MAX driver link points to /max/driver. No max/driver directory. The Python driver is under max/python/max/driver/driver.py.
- **Missed** [AGENTS.md:32](https://github.com/modular/mojo/blob/342bd6a4bd90a073b1a384f6185b900ac8d52858/AGENTS.md#L32) — Run //max/kernels/test/linalg:test_matmul as a Bazel test. max/kernels/test/linalg/BUILD.bazel:50-65 forms target names with src + ".test", yielding test_matmul.mojo.test.
- **Missed** [AGENTS.md:111](https://github.com/modular/mojo/blob/342bd6a4bd90a073b1a384f6185b900ac8d52858/AGENTS.md#L111) — Root docs/ contains the MAX documentation site sources. docs/README.md:3-8 identifies max/docs/site/ as the source. Root docs/ contains only the relocation README.
- **Missed** [AGENTS.md:171](https://github.com/modular/mojo/blob/342bd6a4bd90a073b1a384f6185b900ac8d52858/AGENTS.md#L171) — The matmul benchmark Bazel label is //max/kernels/benchmarks/gpu/linalg:bench_matmul. No BUILD file in gpu/linalg. max/kernels/benchmarks/BUILD.bazel:343-344,369-370 generates //max/kernels/benchmarks:gpu/linalg/bench_matmul.
- **Missed** [AGENTS.md:175](https://github.com/modular/mojo/blob/342bd6a4bd90a073b1a384f6185b900ac8d52858/AGENTS.md#L175) — The kbench command from the root uses benchmarks/gpu/linalg/bench_matmul.yaml. The actual file is max/kernels/benchmarks/gpu/linalg/bench_matmul.yaml. max/kernels/benchmarks/autotune/kbench.py:595-597 resolves inputs from the working directory.
- **Outside** [max/python/docs/docstring-tests.md:23](https://github.com/modular/mojo/blob/342bd6a4bd90a073b1a384f6185b900ac8d52858/max/python/docs/docstring-tests.md#L23) — Ruff checks use //oss/modular/bazel/lint:ruff.check and ruff.check-all. oss/modular/ is missing. bazel/lint/BUILD.bazel:37-40 and bazel/lint/linter.bzl:22 define both under //bazel/lint.
- **Outside** [max/python/docs/docstring-tests.md:68](https://github.com/modular/mojo/blob/342bd6a4bd90a073b1a384f6185b900ac8d52858/max/python/docs/docstring-tests.md#L68) — Ruff configuration is linked at oss/modular/pyproject.toml. No oss/modular/ subdirectory. The section is in root pyproject.toml:140.
- **Outside** [max/python/docs/docstring-tests.md:74](https://github.com/modular/mojo/blob/342bd6a4bd90a073b1a384f6185b900ac8d52858/max/python/docs/docstring-tests.md#L74) — The linter is linked at oss/modular/bazel/lint/lint_docstrings.py. The linked path is absent. bazel/lint/BUILD.bazel:75-76 uses bazel/lint/lint_docstrings.py.
- **Outside** [max/python/docs/README.md:46](https://github.com/modular/mojo/blob/342bd6a4bd90a073b1a384f6185b900ac8d52858/max/python/docs/README.md#L46) — A .github/workflows/maxPythonApiDocCoverage.yaml workflow monitors Python API coverage. That workflow is absent. No workflow in .github/workflows references check_api_coverage.py. Also cited by max/python/docs/docstring-tests.md:92.
- **Outside** [max/python/docs/README.md:56](https://github.com/modular/mojo/blob/342bd6a4bd90a073b1a384f6185b900ac8d52858/max/python/docs/README.md#L56) — The guide links docs/internal/PythonDocstringStyleGuide.md. The linked docs/internal directory and guide do not exist. docs/README.md:3-8 lists the documentation relocation.
- **Matched** [max/python/max/_entrypoints/cli/serve/AGENTS.md:10](https://github.com/modular/mojo/blob/342bd6a4bd90a073b1a384f6185b900ac8d52858/max/python/max/_entrypoints/cli/serve/AGENTS.md#L10) — The engine selection diagram is at max/docs/internal/max-serve/engine-selection.md. No max/docs/internal/max-serve directory or engine-selection.md exists in the pinned checkout.

## [MystenLabs/sui](https://github.com/MystenLabs/sui/tree/8f2519d64f61ee5b2877388a1f3ae2507da847fd)

README, CONTRIBUTING, docs/README, AGENTS and CLAUDE build, lint, profiles, crate paths, framework tests, Move analyzer guide and generated stdlib index checked against Cargo.toml, .cargo/config.toml, scripts/, crates/ and external-crates/move/.

- **Outside** [external-crates/move/crates/move-analyzer/editors/code/CONTRIBUTING.md:9](https://github.com/MystenLabs/sui/blob/8f2519d64f61ee5b2877388a1f3ae2507da847fd/external-crates/move/crates/move-analyzer/editors/code/CONTRIBUTING.md#L9) — The extension can be installed from language/move-analyzer/editors/code. No language/move-analyzer directory exists in either workspace. The package.json is at external-crates/move/crates/move-analyzer/editors/code/package.json. The same stale path occurs on line 61.
- **Outside** [external-crates/move/crates/move-stdlib/docs/overview.md:15](https://github.com/MystenLabs/sui/blob/8f2519d64f61ee5b2877388a1f3ae2507da847fd/external-crates/move/crates/move-stdlib/docs/overview.md#L15) — The generated index links the 22 stdlib module pages under ../std/ (lines 15-36). No external-crates/move/crates/move-stdlib/std/ exists. The pages are in docs/std/ beside the overview, e.g. external-crates/move/crates/move-stdlib/docs/std/address.md:2.

## [AFNetworking/AFNetworking](https://github.com/AFNetworking/AFNetworking/tree/d9f589cc2c1fe9d55eb5eea00558010afea7a41e)

README installation, platform requirements, serialization and upload/download/data selectors checked against Package.swift, AFNetworking.podspec and AFNetworking/ headers and implementations.

- **Missed** [README.md:197](https://github.com/AFNetworking/AFNetworking/blob/d9f589cc2c1fe9d55eb5eea00558010afea7a41e/README.md#L197) — AFURLSessionManager accepts dataTaskWithRequest:completionHandler:. AFNetworking/AFURLSessionManager.h:201-204 requires dataTaskWithRequest:uploadProgress:downloadProgress:completionHandler:. The two-part selector is absent.
- **Missed** [README.md:224](https://github.com/AFNetworking/AFNetworking/blob/d9f589cc2c1fe9d55eb5eea00558010afea7a41e/README.md#L224) — The GET serialization example outputs literal baz[] keys following foo. AFNetworking/AFURLRequestSerialization.m:47-52,106-108,140 percent-escapes brackets and sorts dictionary keys, yielding baz%5B%5D before foo.
- **Missed** [README.md:235](https://github.com/AFNetworking/AFNetworking/blob/d9f589cc2c1fe9d55eb5eea00558010afea7a41e/README.md#L235) — The form body contains literal baz[] keys after foo. AFNetworking/AFURLRequestSerialization.m:47-52,106-108,140,503 uses the same sorted, percent-escaped query serialization for this form body.

## [mirage/ocaml-cohttp](https://github.com/mirage/ocaml-cohttp/tree/7bc3b05f5cd320fefb091998c4058bb93ec95c99)

Verified README opam packages, Cohttp.S.IO, the timeout example and installed client, proxy and server names and host/port arguments against cohttp/src/s.ml, cohttp-lwt-unix/{examples,bin}/dune and bin/cohttp_server_lwt.ml.

## [odin-lang/Odin](https://github.com/odin-lang/Odin/tree/a0f85adaeb7ba85b7c0aed902172cf5cf9023076)

Checked README logo and CI badge paths, platform build scripts build.bat and build_odin.sh, and the example core:fmt printf call against core/fmt/fmt_os.odin and fmt_js.odin.

## [Seldaek/monolog](https://github.com/Seldaek/monolog/tree/b68d165f6e9fe355967ea5d59da48cb0985b25bd)

Checked README Composer package and PHP requirement, PSR-3, Level::Warning and StreamHandler example against composer.json and src/Monolog/{Logger,Level,Handler/StreamHandler}.php. Verified doc/ links and workflow name.

## [ramsey/uuid](https://github.com/ramsey/uuid/tree/cfd1768f056b9dc42dc5f4756de4d9feef885cea)

Checked PHP requirement, Composer script names and hooks, Sphinx build paths and quickstart UUID methods against composer.json, captainhook.json, docs/Makefile and src/Uuid.php.

- **Outside** [CONTRIBUTING.md:76](https://github.com/ramsey/uuid/blob/cfd1768f056b9dc42dc5f4756de4d9feef885cea/CONTRIBUTING.md#L76) — Run composer phpcs to check coding style. composer.json:74-96 has no phpcs script. dev:lint:style invokes phpcs on line 84.
- **Outside** [CONTRIBUTING.md:135](https://github.com/ramsey/uuid/blob/cfd1768f056b9dc42dc5f4756de4d9feef885cea/CONTRIBUTING.md#L135) — CaptainHook runs PHPStan static analysis before committing. captainhook.json:20-51 runs validation and syntax and style lint only. The pre-push hook at lines 12-18 runs composer test, which includes dev:analyze in composer.json:86-95.

## [thephpleague/commonmark](https://github.com/thephpleague/commonmark/tree/10dda5587c8cf062eafe9fd13fe7ceca18ab3fa7)

Checked setup, Composer scripts, Docker PHP version, docs/2.x configuration defaults and CLAUDE.md AST APIs against composer.json, docker/Dockerfile, src/Environment/Environment.php, src/Node/ and src/Parser/.

- **Missed** [CLAUDE.md:85](https://github.com/thephpleague/commonmark/blob/10dda5587c8cf062eafe9fd13fe7ceca18ab3fa7/CLAUDE.md#L85) — src/Node/Block/ contains headings and lists. Heading and ListBlock are in src/Extension/CommonMark/Node/Block/Heading.php:21 and ListBlock.php:22, outside src/Node/Block/.
- **Missed** [CLAUDE.md:86](https://github.com/thephpleague/commonmark/blob/10dda5587c8cf062eafe9fd13fe7ceca18ab3fa7/CLAUDE.md#L86) — src/Node/Inline/ contains emphasis and links. Emphasis and Link are in src/Extension/CommonMark/Node/Inline/Emphasis.php:22 and Link.php:21, outside src/Node/Inline/.
- **Missed** [CLAUDE.md:100](https://github.com/thephpleague/commonmark/blob/10dda5587c8cf062eafe9fd13fe7ceca18ab3fa7/CLAUDE.md#L100) — Query::findAll creates snapshots. src/Node/Query.php:74-90 iterates nodes and yields matches lazily. src/Node/NodeIterator.php:37-48 yields each node before reading its children.
- **Missed** [CLAUDE.md:117](https://github.com/thephpleague/commonmark/blob/10dda5587c8cf062eafe9fd13fe7ceca18ab3fa7/CLAUDE.md#L117) — BlockStartParserInterface requires both tryStart() and tryContinue(). src/Parser/Block/BlockStartParserInterface.php:22-33 declares only tryStart(). BlockContinueParserInterface.php:57 declares tryContinue().

## [psake/psake](https://github.com/psake/psake/tree/596d5e206e3a58f22cdff519fadd71ffe7b63216)

README, CLAUDE and AGENTS checked against build.ps1, requirements.psd1, src/psake.psd1, src/classes/ and tests/.

- **Missed** [AGENTS.md:40](https://github.com/psake/psake/blob/596d5e206e3a58f22cdff519fadd71ffe7b63216/AGENTS.md#L40) — The layout lists unnumbered class files PsakeTask.ps1, PsakeBuildPlan.ps1 and PsakeBuildResult.ps1. src/classes/ contains 0_PsakeTask.ps1, 2_PsakeBuildPlan.ps1 and 1_PsakeBuildResult.ps1 instead.
- **Missed** [AGENTS.md:148](https://github.com/psake/psake/blob/596d5e206e3a58f22cdff519fadd71ffe7b63216/AGENTS.md#L148) — build.ps1 bootstraps psake 4.9.1 to invoke psakefile.ps1. No psakefile.ps1 exists. build.ps1:49-56 loads requirements.psd1, which omits psake, and build.ps1:414 calls Invoke-Step.
- **Missed** [AGENTS.md:150](https://github.com/psake/psake/blob/596d5e206e3a58f22cdff519fadd71ffe7b63216/AGENTS.md#L150) — The development module is 5.0.0. src/psake.psd1:3 sets ModuleVersion to 5.0.5. build.ps1:32-36 reads it.
- **Missed** [AGENTS.md:153](https://github.com/psake/psake/blob/596d5e206e3a58f22cdff519fadd71ffe7b63216/AGENTS.md#L153) — Pester and CreateMarkdownHelp run in child processes. build.ps1:187-211 imports the module and calls Invoke-Pester directly. Lines 241-248 call New-MarkdownHelp directly.
- **Missed** [AGENTS.md:171](https://github.com/psake/psake/blob/596d5e206e3a58f22cdff519fadd71ffe7b63216/AGENTS.md#L171) — ./build.ps1 -Docs lists available tasks. build.ps1:2-29 accepts only Task and Bootstrap as custom parameters. No Docs parameter exists.

## [prisma/prisma-examples](https://github.com/prisma/prisma-examples/tree/b8732b161e856fd79a1822f04640c095161ab13a)

Checked root example links against the checkout, Next.js and Express versions in orm/*/package.json, contributor example categories in tests/orm.test.ts and workflow in .github/workflows/test.yaml.

- **Matched** [README.md:25](https://github.com/prisma/prisma-examples/blob/b8732b161e856fd79a1822f04640c095161ab13a/README.md#L25) — View full CI status links to #ci-status. No heading or explicit anchor in README.md defines ci-status. The adjacent badge instead links to the Actions workflow.

## [grpc/grpc-proto](https://github.com/grpc/grpc-proto/tree/a0515b76877ff1298b0f430198043705a216541d)

README health package example, load balancing services and Bazel integration checked against grpc/health/v1/health.proto, grpc/lb/v1/, BUILD.bazel and MODULE.bazel.

## [puppetlabs/puppetlabs-stdlib](https://github.com/puppetlabs/puppetlabs-stdlib/tree/4e9cc1027efbbce1b8120623284a500132dcb94f)

Compared README type headings and examples with `types/**/*.pp` and REFERENCE.md. Checked stage order, stdlib inclusion and Facter names against manifests/*.pp and lib/facter.

- **Missed** [README.md:448](https://github.com/puppetlabs/puppetlabs-stdlib/blob/4e9cc1027efbbce1b8120623284a500132dcb94f/README.md#L448) — The IPv6 type is named Stdlib::IP::Address::V6::Alternate. types/ip/address/v6/alternative.pp:2 defines Stdlib::IP::Address::V6::Alternative. There is no Alternate alias.
- **Missed** [README.md:464](https://github.com/puppetlabs/puppetlabs-stdlib/blob/4e9cc1027efbbce1b8120623284a500132dcb94f/README.md#L464) — The no-subnet variant is named Stdlib::IP::Address::V6::Nosubnet::Alternate. types/ip/address/v6/nosubnet/alternative.pp:2 defines Stdlib::IP::Address::V6::Nosubnet::Alternative. The same stale name appears at README.md:458.

## [pallets/click](https://github.com/pallets/click/tree/656c391b60c93f2cb052967f7e9c66a8d678900d)

Compared public click.* symbols and greeting snippet against src/click/__init__.py, decorators.py and utils.py. Checked quickstart example directories, docs/testing.md against testing.py, and contributor tox environments against pyproject.toml.

## [pallets/itsdangerous](https://github.com/pallets/itsdangerous/tree/672971d66a2ef9f85151e53283113f33d642dabd)

Checked README URLSafeSerializer import, constructor, dumps/loads methods and timed variant against src/itsdangerous/{__init__,serializer,url_safe}.py. Checked docs/index.rst install name against pyproject.toml.

## [psf/black](https://github.com/psf/black/tree/9eda7352ad186d780eae92560731b79171cf9cff)

Compared Python minimum and install extras in README and docs with pyproject.toml. Checked CLI flags and config discovery against src/black/__init__.py and files.py, contributor commands against tox.ini, tests/conftest.py, scripts/ and release workflows.

## [tidyverse/dplyr](https://github.com/tidyverse/dplyr/tree/819c99f7284b3a413b391c60bea49ae7bfb8bafc)

Checked README starwars examples and package installation, .claude/CLAUDE.md R minimum and test layout, and contributor tooling against DESCRIPTION, NAMESPACE, tests/testthat, air.toml and _pkgdown.yml.

## [rack/rack](https://github.com/rack/rack/tree/9ea4721aa55ca62e02f2083ffa1e3a1a2cea730e)

README installation, middleware, parameter limits, GETTING-STARTED request examples, UPGRADE-GUIDE and contributor test task checked against rack.gemspec, lib/rack/, SPEC.rdoc and Rakefile.

- **Missed** [README.md:274](https://github.com/rack/rack/blob/9ea4721aa55ca62e02f2083ffa1e3a1a2cea730e/README.md#L274) — multipart_file_limit is the maximum accepted count of file parts, default 128. lib/rack/multipart/parser.rb:307-317,335-342 rejects the part when the new count is >= the limit. With the default in lib/rack/utils.rb:75, only 127 file parts are accepted.
- **Missed** [README.md:286](https://github.com/rack/rack/blob/9ea4721aa55ca62e02f2083ffa1e3a1a2cea730e/README.md#L286) — multipart_total_part_limit is the maximum accepted total parts, default 4096. lib/rack/multipart/parser.rb:307-308,346-353 rejects the part when the new count is >= the limit. lib/rack/utils.rb:79 sets 4096, so the maximum accepted count is 4095.

## [ruby/rake](https://github.com/ruby/rake/tree/09a299d8f43047b7685a65e1862163a23581346a)

Checked README.rdoc installation, runtime minimum, RDoc links and command-line options against rake.gemspec, Rakefile, doc/command_line_usage.rdoc and lib/rake/application.rb.

- **Outside** [README.rdoc:132](https://github.com/ruby/rake/blob/09a299d8f43047b7685a65e1862163a23581346a/README.rdoc#L132) — Rake requires Ruby 2.0.0 or later. rake.gemspec:100 requires Ruby >= 2.3.

## [sinatra/sinatra](https://github.com/sinatra/sinatra/tree/2e3f79139154b8bfdaad7ad516f35dcb0e70446a)

README installation, default port/server, templates and Ruby support plus CONTRIBUTING links checked against lib/sinatra/base.rb, sinatra.gemspec and checkout.

- **Outside** [CONTRIBUTING.md:72](https://github.com/sinatra/sinatra/blob/2e3f79139154b8bfdaad7ad516f35dcb0e70446a/CONTRIBUTING.md#L72) — Links to ten translated README files, beginning with README.ja.md, as available on main. Only README.md exists at root. All ten targets in lines 72-82 (ja, de, zh, ru, pt-pt, pt-br, fr, es, ko, hu) are missing.

## [BurntSushi/memchr](https://github.com/BurntSushi/memchr/tree/9a179612d1a534ccd33546b9b21b44cc4ab3dfa6)

README MSRV, std/alloc feature behavior, forward/reverse search and SIMD targets checked against Cargo.toml, src/lib.rs, src/memmem/mod.rs and src/arch/. Reviewed CONTRIBUTING link.

## [dtolnay/thiserror](https://github.com/dtolnay/thiserror/tree/6e9c3187672d4500180e58ccf1944c0a40ca7d3e)

Verified README dependency major, derive attributes and backtrace handling against Cargo.toml and impl/src/{lib,expand}.rs. Checked compiler floors and nightly tests.

- **Missed** [README.md:125](https://github.com/dtolnay/thiserror/blob/6e9c3187672d4500180e58ccf1944c0a40ca7d3e/README.md#L125) — The stated nightly Rust floor for Backtrace is 1.73, repeated at line 142. Cargo.toml:12 and impl/Cargo.toml:9 both declare rust-version 1.77, so the stated 1.73 floor is too low for the current crates.

## [rust-lang/regex](https://github.com/rust-lang/regex/tree/fde4946d4a3cb367338a21493ec91ec7106a12b4)

README MSRV, std/perf/unicode features, capture extraction, bytes and RegexSet examples checked against Cargo.toml, src/lib.rs, src/regex/string.rs, src/regexset/string.rs and regex-syntax/src/unicode_tables/.

## [typelevel/cats](https://github.com/typelevel/cats/tree/f5b36d257b2e863b144a755ac11332ba394bc1d2)

Compared README Scala versions and Cats modules to build.sbt. Sampled jump-start syntax and checked contributor sbt startup file, MiMa, CI jobs and Nix tools in scripts/, .github/workflows/ and shell.nix.

- **Outside** [CONTRIBUTING.md:119](https://github.com/typelevel/cats/blob/f5b36d257b2e863b144a755ac11332ba394bc1d2/CONTRIBUTING.md#L119) — Copying scripts/sbtrc-JVM makes catsJVM the default project. scripts/sbtrc-JVM:1 defines only an alias named boot, which selects coreJVM when invoked. It never selects catsJVM.
- **Outside** [CONTRIBUTING.md:171](https://github.com/typelevel/cats/blob/f5b36d257b2e863b144a755ac11332ba394bc1d2/CONTRIBUTING.md#L171) — Travis checks Scala binary compatibility on pull requests. .github/workflows/ci.yml:10-12,31,121 runs the GitHub Actions Scala matrix and mimaReportBinaryIssues. The tree has no .travis.yml. Line 214 also attributes CI to Travis.

## [ashinn/chibi-scheme](https://github.com/ashinn/chibi-scheme/tree/6fb43bd7e7a28d8b9675b8f7b7ec38c6c102fb2b)

Compared README, README-win32.md and CONTRIBUTING.md build, test, docs, js, PREFIX and init-dev instructions with Makefile, Makefile.detect, Makefile.libs, .githooks and lib/scheme/small.sld.

## [OpenZeppelin/openzeppelin-contracts](https://github.com/OpenZeppelin/openzeppelin-contracts/tree/105ba5cd269c1d27fe997abbde1005084612880b)

Checked ERC721 import and constructor in contracts/token/ERC721/ERC721.sol, docs/README.md watch script and CLAUDE.md paths, script names and harness commands against package.json, scripts/checks, fv/Makefile, fv/run.js, .claude/skills and hardhat.config.ts.

## [golang-migrate/migrate](https://github.com/golang-migrate/migrate/tree/4935730db2c8259f5b4470d7fe57e226527aea45)

Checked driver links, migrations CLI flags, Go APIs and contribution commands against internal/cli/main.go, migrate.go, go.mod, Dockerfile and Makefile.

- **Outside** [CONTRIBUTING.md:5](https://github.com/golang-migrate/migrate/blob/4935730db2c8259f5b4470d7fe57e226527aea45/CONTRIBUTING.md#L5) — Go 1.11+ with module support suffices for development. go.mod:3 declares go 1.26.0 and Dockerfile:1 uses Go 1.26.
- **Outside** [CONTRIBUTING.md:18](https://github.com/golang-migrate/migrate/blob/4935730db2c8259f5b4470d7fe57e226527aea45/CONTRIBUTING.md#L18) — Setting SOURCE and DATABASE narrows the test packages run by make test-short. Makefile:32-33 and 42-46 print these settings but execute go test with ./... unconditionally. No Go test code reads those variables.

## [pressly/goose](https://github.com/pressly/goose/tree/816f48e95a58777a2344de1e253b94e262b184a9)

Compared README driver tags, flags, SQL examples, embed calls and container setup with cmd/goose/, db.go, up.go, goose.go and goreleaser.Dockerfile. Verified AGENTS.md pin commands in Makefile and scripts/go-deps.sh.

- **Missed** [README.md:114](https://github.com/pressly/goose/blob/816f48e95a58777a2344de1e253b94e262b184a9/README.md#L114) — The distributed goose CLI can run goose spanner ... status. cmd/goose/main.go:174 calls OpenDBWithDriver. db.go:30-31,43-44 passes spanner to sql.Open, but cmd/goose/ imports no driver for that name. The driver import exists in internal/testing/testdb/spanner.go:11 under the separate internal/testing/go.mod:9.

## [sqlc-dev/sqlc](https://github.com/sqlc-dev/sqlc/tree/3b51bc5999fa5e696075a7cfea6f8faadd4a35da)

README, CLAUDE build/test and CI commands, installation, plugin examples, override type links and CLI flags checked against Makefile, go.mod, .github/workflows/ci.yml, internal/config, internal/cmd and internal/codegen/golang/.

- **Matched** [docs/howto/overrides.md:51](https://github.com/sqlc-dev/sqlc/blob/3b51bc5999fa5e696075a7cfea6f8faadd4a35da/docs/howto/overrides.md#L51) — PostgreSQL and MySQL mappings are linked as internal/codegen/golang/postgresql_type.go and mysql_type.go. Both files are absent. Mappings now live in internal/codegen/golang/gotype/postgresql.go:53 and internal/codegen/golang/gotype/mysql.go:23.
- **Missed** [docs/reference/cli.md:26](https://github.com/sqlc-dev/sqlc/blob/3b51bc5999fa5e696075a7cfea6f8faadd4a35da/docs/reference/cli.md#L26) — sqlc accepts a global --no-database flag. internal/cmd/cmd.go:39-53 registers only --file as a custom global flag. No no-database flag exists in internal/cmd or cmd/sqlc.
- **Missed** [CLAUDE.md:97](https://github.com/sqlc-dev/sqlc/blob/3b51bc5999fa5e696075a7cfea6f8faadd4a35da/CLAUDE.md#L97) — go test -v ./internal/config -run TestConfig selects a test function. internal/config/config_test.go:26,79 defines TestBadConfigs and TestInvalidConfig. Neither matches TestConfig, and there are no other tests in this package.

## [albertodemichelis/squirrel](https://github.com/albertodemichelis/squirrel/tree/f9267f2f2a9afa1face89d8ea078c686331e30d1)

Checked release version, Make and CMake setup and documentation build paths, and compared API and embedding examples to declarations in include/squirrel.h.

- **Outside** [COMPILE:29](https://github.com/albertodemichelis/squirrel/blob/f9267f2f2a9afa1face89d8ea078c686331e30d1/COMPILE#L29) — CMake 3.4 suffices for Windows shared builds, and older CMake for other builds. CMakeLists.txt:1 requires CMake 3.12 unconditionally.
- **Outside** [doc/source/reference/api/object_manipulation.rst:40](https://github.com/albertodemichelis/squirrel/blob/f9267f2f2a9afa1face89d8ea078c686331e30d1/doc/source/reference/api/object_manipulation.rst#L40) — sq_arraypop takes only the VM and stack index. include/squirrel.h:312 requires a third argument, SQBool pushval.
- **Outside** [doc/source/reference/embedding/debug_interface.rst:47](https://github.com/albertodemichelis/squirrel/blob/f9267f2f2a9afa1face89d8ea078c686331e30d1/doc/source/reference/embedding/debug_interface.rst#L47) — Call stack retrieval is named sq_getstackinfos(). include/squirrel.h:367 declares sq_stackinfos. No sq_getstackinfos exists.
- **Outside** [doc/source/reference/embedding/debug_interface.rst:53](https://github.com/albertodemichelis/squirrel/blob/f9267f2f2a9afa1face89d8ea078c686331e30d1/doc/source/reference/embedding/debug_interface.rst#L53) — sq_getlocal returns SQInteger. include/squirrel.h:328 returns const SQChar *.
- **Outside** [doc/source/reference/api/virtual_machine.rst:282](https://github.com/albertodemichelis/squirrel/blob/f9267f2f2a9afa1face89d8ea078c686331e30d1/doc/source/reference/api/virtual_machine.rst#L282) — The shared and VM release hook documentation uses SQRELESEHOOK. include/squirrel.h:178,210-213 defines and uses SQRELEASEHOOK. The typo recurs at lines 285, 295, 298.
- **Outside** [doc/source/reference/api/virtual_machine.rst:300](https://github.com/albertodemichelis/squirrel/blob/f9267f2f2a9afa1face89d8ea078c686331e30d1/doc/source/reference/api/virtual_machine.rst#L300) — The foreign pointer setter is sq_setforeignpointer(). include/squirrel.h:206 declares sq_setforeignptr.
- **Outside** [doc/source/reference/api/virtual_machine.rst:338](https://github.com/albertodemichelis/squirrel/blob/f9267f2f2a9afa1face89d8ea078c686331e30d1/doc/source/reference/api/virtual_machine.rst#L338) — The exception payload is set with sq_thowerror(). include/squirrel.h:331 declares sq_throwerror.

## [bazelbuild/rules_go](https://github.com/bazelbuild/rules_go/tree/d8f65021c8677051eb4478ed644b61d9fbc55e2f)

Verified README.rst references, Bazel version constraint, workspace toolchain declarations, Bzlmod SDK tags and Go 1.20 fallback in MODULE.bazel, go/deps.bzl, go/extensions.bzl and go/private/{extensions,go_mod}.bzl.

## [Alamofire/Alamofire](https://github.com/Alamofire/Alamofire/tree/e2b7fd322870326a017e5612c99d66862e4256d2)

Compared platform/install instructions against all three Swift manifests, Alamofire.podspec and Alamofire.xcodeproj/project.pbxproj. Checked local contribution and installation links.

- **Missed** [README.md:92](https://github.com/Alamofire/Alamofire/blob/e2b7fd322870326a017e5612c99d66862e4256d2/README.md#L92) — Swift Package Manager is listed as supporting iOS 10, macOS 10.12, tvOS 10 and watchOS 3. Package@swift-6.2.swift:29-32 and Package@swift-6.3.swift:29-32 require iOS/tvOS 12, macOS 10.13 and watchOS 4. Package.swift:29-32 sets higher minima again. The advertised minima match CocoaPods.
- **Missed** [README.md:197](https://github.com/Alamofire/Alamofire/blob/e2b7fd322870326a017e5612c99d66862e4256d2/README.md#L197) — The bottom Alamofire.framework under Products is the macOS framework. Alamofire.xcodeproj/project.pbxproj:1248-1260 lists five frameworks. The second is macOS (1418), while the last is visionOS (1348).
- **Matched** [README.md:33](https://github.com/Alamofire/Alamofire/blob/e2b7fd322870326a017e5612c99d66862e4256d2/README.md#L33) — The contents link to #donations. README.md has no Donations heading or matching anchor. The funding section is Sponsorship on line 242.
- **Outside** [CONTRIBUTING.md:12](https://github.com/Alamofire/Alamofire/blob/e2b7fd322870326a017e5612c99d66862e4256d2/CONTRIBUTING.md#L12) — The certificate link points to #developers-certificate-of-origin. CONTRIBUTING.md:54 names the section Developer’s Certificate of Origin 1.1. Its generated anchor includes the version suffix -11.

## [SnapKit/SnapKit](https://github.com/SnapKit/SnapKit/tree/250529bec615066185ff328984855101820fcbee)

Compared README platform and toolchain requirements, package name, language mode and quick-start constraints with Package.swift, Sources/ConstraintViewDSL.swift and Sources/ConstraintMaker.swift. Checked section anchors.

- **Matched** [README.md:13](https://github.com/SnapKit/SnapKit/blob/250529bec615066185ff328984855101820fcbee/README.md#L13) — Migration Guides links to #migration-guides. No Migration Guides heading or explicit target exists. README.md goes from Requirements at line 20 to Communication at line 26.

## [onevcat/Kingfisher](https://github.com/onevcat/Kingfisher/tree/cc82a37d97fb340b72253fffa74d2c92de6e3b79)

README, README-LLM, AGENTS, docs build, deployment, test and file inventories checked against Package.swift, fastlane/Fastfile, .github/workflows/ and Sources/.

- **Missed** [AGENTS.md:20](https://github.com/onevcat/Kingfisher/blob/cc82a37d97fb340b72253fffa74d2c92de6e3b79/AGENTS.md#L20) — The tests lane runs tests on watchOS. fastlane/Fastfile:18-23 tests macOS, iOS, tvOS and visionOS but only builds watchOS.
- **Missed** [docs/build-system.md:45](https://github.com/onevcat/Kingfisher/blob/cc82a37d97fb340b72253fffa74d2c92de6e3b79/docs/build-system.md#L45), [docs/deployment.md:133](https://github.com/onevcat/Kingfisher/blob/cc82a37d97fb340b72253fffa74d2c92de6e3b79/docs/deployment.md#L133) — swift test runs the package tests. Package.swift:16-23 declares only the Kingfisher library target and no test target. Tests are instead run through fastlane/Fastfile:44-56.
- **Matched** [docs/project-overview.md:60](https://github.com/onevcat/Kingfisher/blob/cc82a37d97fb340b72253fffa74d2c92de6e3b79/docs/project-overview.md#L60) — WatchKit support is in Sources/Extensions/WKInterfaceImage+Kingfisher.swift. That file is absent. Sources/Extensions/HasImageComponent+Kingfisher.swift:75 extends WKInterfaceImage.
- **Matched** [docs/project-overview.md:62](https://github.com/onevcat/Kingfisher/blob/cc82a37d97fb340b72253fffa74d2c92de6e3b79/docs/project-overview.md#L62) — The tvOS monogram extension lives in Sources/Extensions/TVMonogramView+Kingfisher.swift. That file is absent. Sources/Extensions/HasImageComponent+Kingfisher.swift:85 extends TVMonogramView.

## [teal-language/tl](https://github.com/teal-language/tl/tree/28b9e8148adf3aaec029c753c96034adcfd86c6b)

README and docs/src setup, generation, loader and contributor bootstrap checked against tl-dev-2.rockspec, tl, tl.lua, tlcli/main.tl, tlcli/commands/gen.tl, Makefile and extras/make.sh.

- **Missed** [docs/src/developing.md:12](https://github.com/teal-language/tl/blob/28b9e8148adf3aaec029c753c96034adcfd86c6b/docs/src/developing.md#L12) — tl.lua drives the currently running CLI compiler. tl:10-13 requires teal and tlcli.main. Makefile:102-104 builds separate bundles for teal.init (teal.lua) and the compatibility module teal.api.v2 (tl.lua).
- **Missed** [docs/src/developing.md:27](https://github.com/teal-language/tl/blob/28b9e8148adf3aaec029c753c96034adcfd86c6b/docs/src/developing.md#L27) — git checkout tl.lua restores the generated compiler code after make. Makefile:8-35,65-66,102-107 and extras/make.sh:51-59 also replace generated Lua modules under teal/ and tlcli/ and generate teal.lua. Restoring tl.lua alone leaves those changes.

## [a-h/templ](https://github.com/a-h/templ/tree/9a0eb3c1ff5183003340005fd4d78fb34d465bfe)

Verified README fuzz paths, docs CLI flags and sample links against cmd/templ/generatecmd/main.go, examples/ and generator/. Compared contributor architecture and tests against parser/v2 and internal/format.

- **Outside** [CONTRIBUTING.md:32](https://github.com/a-h/templ/blob/9a0eb3c1ff5183003340005fd4d78fb34d465bfe/CONTRIBUTING.md#L32) — The parser directory contains v1 and v2 parsers. parser/ contains only v2/. docs/docs/16-faq/index.md:5 places the migration command in earlier releases.
- **Outside** [CONTRIBUTING.md:36](https://github.com/a-h/templ/blob/9a0eb3c1ff5183003340005fd4d78fb34d465bfe/CONTRIBUTING.md#L36) — Automatic formatting tests live in types_test.go. No types_test.go exists. internal/format/format_test.go:13 defines TestFormatting.
- **Outside** [CONTRIBUTING.md:43](https://github.com/a-h/templ/blob/9a0eb3c1ff5183003340005fd4d78fb34d465bfe/CONTRIBUTING.md#L43) — TemplateFile.Header has type []GoExpression. parser/v2/types.go:118-120 declares Header []*TemplateFileGoExpression.

## [apache/thrift](https://github.com/apache/thrift/tree/f6048b7b11d27084e76f655c1ab17cb0a3110c39)

Checked README build paths, Windows guidance and AGENTS.md commands against build/, Makefile.am, configure.ac and doc/. Confirmed the whitepaper source and agent policy links.

- **Outside** [CONTRIBUTING.md:37](https://github.com/apache/thrift/blob/f6048b7b11d27084e76f655c1ab17cb0a3110c39/CONTRIBUTING.md#L37) — Thrift Coding Standards links to /docs/coding_standards. No docs/ directory exists. doc/coding_standards.md:1 names the intended guide.
- **Outside** [CONTRIBUTING.md:50](https://github.com/apache/thrift/blob/f6048b7b11d27084e76f655c1ab17cb0a3110c39/CONTRIBUTING.md#L50) — Native Windows C++ instructions link to /build/wincpp/README.md. build/wincpp/ does not exist. build/ contains cmake/ and windows/ with separate READMEs.

## [tlaplus/Examples](https://github.com/tlaplus/Examples/tree/59fd4c8af32d7e4d6787a5547a8955a0e0aa893e)

Compared DEVELOPING.md links and sample switches with .github/scripts Python parsers and setup scripts. Compared CONTRIBUTING.md metadata and README table rules with manifest-schema.json and check_markdown_table.py.

- **Outside** [DEVELOPING.md:14](https://github.com/tlaplus/Examples/blob/59fd4c8af32d7e4d6787a5547a8955a0e0aa893e/DEVELOPING.md#L14) — The manifest feature check link includes a trailing backtick in the path. The script is .github/scripts/check_manifest_features.py.

## [radix-ui/primitives](https://github.com/radix-ui/primitives/tree/1f2d5fa3d4c75b41cbde50f7b54746fde9af5a92)

README, AGENTS and .github/CONTRIBUTING package structure, Storybook, changesets, pnpm build, test, types, formatting and lint commands checked against package.json, pnpm-workspace.yaml and packages/react/accordion/.

## [remix-run/react-router](https://github.com/remix-run/react-router/tree/be57755bccfb62233f3dbf456317a30ceadbe2b0)

Checked AGENTS.md scripts, key files, templates, DEVELOPMENT.md release workflow and local docs links. Compared 77 distinct names imported from react-router in docs against packages/react-router/index.ts and checked DOM-only APIs in dom-export.ts.

- **Missed** [AGENTS.md:67](https://github.com/remix-run/react-router/blob/be57755bccfb62233f3dbf456317a30ceadbe2b0/AGENTS.md#L67) — vite-6-template/ is available for integration tests. integration/helpers/vite.ts:235-239 and integration/helpers/templates.ts:3-8 enumerate Vite 7 and 8 templates. No Vite 6 template exists.
- **Missed** [AGENTS.md:74](https://github.com/remix-run/react-router/blob/be57755bccfb62233f3dbf456317a30ceadbe2b0/AGENTS.md#L74) — The shared test example uses vite-5-template. No such directory or template name exists. integration/helpers/vite.ts:235-239 defines Vite 7 and 8 templates.
- **Missed** [docs/api/rsc/createCallServer.md:37](https://github.com/remix-run/react-router/blob/be57755bccfb62233f3dbf456317a30ceadbe2b0/docs/api/rsc/createCallServer.md#L37) — The example imports unstable_createCallServer from react-router. packages/react-router/dom-export.ts:18 exports it from react-router/dom. The root packages/react-router/index.ts:304-345 does not export it.
- **Missed** [docs/api/rsc/getRSCStream.md:38](https://github.com/remix-run/react-router/blob/be57755bccfb62233f3dbf456317a30ceadbe2b0/docs/api/rsc/getRSCStream.md#L38), [docs/api/rsc/RSCHydratedRouter.md:36](https://github.com/remix-run/react-router/blob/be57755bccfb62233f3dbf456317a30ceadbe2b0/docs/api/rsc/RSCHydratedRouter.md#L36) — The hydration example imports unstable_getRSCStream and unstable_RSCHydratedRouter from react-router. packages/react-router/dom-export.ts:19-21 exports them from react-router/dom. Both are absent from packages/react-router/index.ts:304-345.

## [tailwindlabs/headlessui](https://github.com/tailwindlabs/headlessui/tree/eea57cf46fd6767ed1059012f7073b88eb159fba)

Checked README package names, insiders release and contributor scripts against root and workspace package.json files, .github/workflows/release.yml and scripts/{lint,test}.sh.

- **Outside** [.github/CONTRIBUTING.md:38](https://github.com/tailwindlabs/headlessui/blob/eea57cf46fd6767ed1059012f7073b88eb159fba/.github/CONTRIBUTING.md#L38) — npm lint runs the formatting script. package.json:23 defines lint as a package script, invoked with npm run lint, as on line 42. npm lint is not a built-in command.
- **Outside** [.github/CONTRIBUTING.md:66](https://github.com/tailwindlabs/headlessui/blob/eea57cf46fd6767ed1059012f7073b88eb159fba/.github/CONTRIBUTING.md#L66) — The React playground is at packages/playground-react. The package is in playgrounds/react/package.json:2. packages/playground-react does not exist.
- **Outside** [.github/CONTRIBUTING.md:66](https://github.com/tailwindlabs/headlessui/blob/eea57cf46fd6767ed1059012f7073b88eb159fba/.github/CONTRIBUTING.md#L66) — React examples are in the playground pages directory. playgrounds/react/ has no pages/. The examples live in page-examples/ and routing is under app/.
- **Outside** [.github/CONTRIBUTING.md:66](https://github.com/tailwindlabs/headlessui/blob/eea57cf46fd6767ed1059012f7073b88eb159fba/.github/CONTRIBUTING.md#L66) — The Vue playground is at packages/playground-vue. The package is in playgrounds/vue/package.json:2. packages/playground-vue does not exist.
- **Outside** [.github/CONTRIBUTING.md:120](https://github.com/tailwindlabs/headlessui/blob/eea57cf46fd6767ed1059012f7073b88eb159fba/.github/CONTRIBUTING.md#L120) — Running npm run react playground starts the Vue watcher. package.json:14,17 and packages/@headlessui-{react,vue}/package.json:41 route each command to its own playground. playgrounds/vue/package.json:12 runs the Vue watcher. playgrounds/react/package.json:9 runs React.

## [date-fns/date-fns](https://github.com/date-fns/date-fns/tree/a9739fb3e5384a810e90d7376446f6d84ecc5029)

README, CONTRIBUTING and AGENTS paths, REPL, build, lint and locale tasks compared with package.json, mise.toml and pkgs/core/.

- **Matched** [AGENTS.md:11](https://github.com/date-fns/date-fns/blob/a9739fb3e5384a810e90d7376446f6d84ecc5029/AGENTS.md#L11) — The locale contributor guide is at core/docs/i18nContributionGuide.md. No root core/ directory. The guide is pkgs/core/docs/i18nContributionGuide.md.
- **Outside** [CONTRIBUTING.md:101](https://github.com/date-fns/date-fns/blob/a9739fb3e5384a810e90d7376446f6d84ecc5029/CONTRIBUTING.md#L101) — The REPL example loads require('./src/toDate').default. No root src/toDate. pkgs/core/src/toDate/index.ts:42 exports the named function toDate, without a default export.
- **Outside** [CONTRIBUTING.md:113](https://github.com/date-fns/date-fns/blob/a9739fb3e5384a810e90d7376446f6d84ecc5029/CONTRIBUTING.md#L113) — Run ./scripts/build/package.sh from the checkout and link from lib/. The script is pkgs/core/scripts/build/package.sh. Lines 58-60 set output to dist/date-fns.
- **Outside** [CONTRIBUTING.md:127](https://github.com/date-fns/date-fns/blob/a9739fb3e5384a810e90d7376446f6d84ecc5029/CONTRIBUTING.md#L127) — ESLint is the project linter. mise.toml:25-29 uses oxfmt and oxlint. pkgs/core/package.json:8170 also specifies oxlint.
- **Outside** [CONTRIBUTING.md:131](https://github.com/date-fns/date-fns/blob/a9739fb3e5384a810e90d7376446f6d84ecc5029/CONTRIBUTING.md#L131) — Run pnpm run lint from the root. Root package.json:1-13 contains no scripts. mise.toml:28-29 defines the root lint task.

## [sindresorhus/is](https://github.com/sindresorhus/is/tree/e9c026c611c1160eaad50da00be4e676b626018f)

Compared readme.md predicate headings and named exports to source/index.ts. Checked AGENTS.md branding and assertions against source/types.ts, source/index.ts and test/type-tests.ts.

- **Outside** [readme.md:106](https://github.com/sindresorhus/is/blob/e9c026c611c1160eaad50da00be4e676b626018f/readme.md#L106) — All methods below take a value and return a boolean. source/index.ts:493 and 827 define isArrayOf and isOneOf as factories returning predicate functions.
- **Missed** [AGENTS.md:9](https://github.com/sindresorhus/is/blob/e9c026c611c1160eaad50da00be4e676b626018f/AGENTS.md#L9) — Assertion functions use plain types instead of branded types. source/index.ts:1097 and 1967 declare assert.urlString and assertUrlString with the branded UrlString defined at source/types.ts:88.

## [sindresorhus/ts-extras](https://github.com/sindresorhus/ts-extras/tree/022dd35fafe5b791b5d294bd17047cdc42002d5b)

Compared README entries to source/index.ts and linked source files. Verified AGENTS.md npm test stages, internal helper paths, test layout and README enforcement in package.json and test/.

- **Missed** [AGENTS.md:16](https://github.com/sindresorhus/ts-extras/blob/022dd35fafe5b791b5d294bd17047cdc42002d5b/AGENTS.md#L16) — Every source file has a matching test file, one per source. source/index.ts:20-21,28 exports separate source files for isPropertyDefined, isPropertyPresent and isInteger. Tests are grouped in test/is-property.ts:4 and test/is-number-guards.ts:7. Their same-name test files do not exist.
- **Missed** [AGENTS.md:17](https://github.com/sindresorhus/ts-extras/blob/022dd35fafe5b791b5d294bd17047cdc42002d5b/AGENTS.md#L17) — Lint enforces one README entry per export. test/readme.ts:25 implements the assertion as a Node test. package.json:20 runs the Node tests separately after xo.

## [vlang/markdown](https://github.com/vlang/markdown/tree/6fde72e7216551fa1791a9af62d9012ac5e6aa25)

README install module name, md4c backend, markdown.to_html signature and heading output checked against v.mod, html.v, md4c.v and markdown_test.v.

## [ghdl/ghdl](https://github.com/ghdl/ghdl/tree/bc6702dccab608b974fae2c234c54be3cbd037e8)

Checked README guide link, libghdl configure flags and pyGHDL entry points against .github/CONTRIBUTING.md, configure, setup.py and pyGHDL/cli.

- **Matched** [README.md:116](https://github.com/ghdl/ghdl/blob/bc6702dccab608b974fae2c234c54be3cbd037e8/README.md#L116) — The contribution guide link targets root CONTRIBUTING.md and describes it as pending creation. The root file is absent. The guide already exists at .github/CONTRIBUTING.md:1.
- **Missed** [README.md:133](https://github.com/ghdl/ghdl/blob/bc6702dccab608b974fae2c234c54be3cbd037e8/README.md#L133) — Only ghdl-ls currently uses pyGHDL. setup.py:93-94 also registers ghdl-dom via pyGHDL.cli.dom, which imports pyGHDL.libghdl at pyGHDL/cli/dom.py:60.

## [webgpu/webgpu-samples](https://github.com/webgpu/webgpu-samples/tree/e040ec1a20dbbe01afed30c812e825b2639cfe5b)

README npm ci, start, build, serve and tooling verified in package-lock.json, package.json, rollup.config.js and build/tools/.

- **Missed** [README.md:19](https://github.com/webgpu/webgpu-samples/blob/e040ec1a20dbbe01afed30c812e825b2639cfe5b/README.md#L19) — npm run serve starts a production server for already built assets. package.json:16-19 maps serve to the same development script as start. build/tools/serve.js:6-18 runs the Rollup watcher and copy process alongside the server. npm run server serves out directly.

## [zigtools/zls](https://github.com/zigtools/zls/tree/ceb8d3f6a070cfd7b596406f799fbb693c3c92ff)

Compared build, test filtering, install path, analysis and feature tests, Tracy option and build-on-save claims with build.zig, build.zig.zon, src/Config.zig, src/Server.zig, tests/ and CI.

- **Missed** [README.md:21](https://github.com/zigtools/zls/blob/ceb8d3f6a070cfd7b596406f799fbb693c3c92ff/README.md#L21) — The source build command uses -Doptimize=ReleaseSafe. build.zig:33 uses standard Zig optimization options. src/tools/langref.html.in:6127-6130 lists debug, safe, fast and small. .github/workflows/artifacts.yml:68 and flake.nix:72 use -Doptimize=safe.
- **Missed** [README.md:34](https://github.com/zigtools/zls/blob/ceb8d3f6a070cfd7b596406f799fbb693c3c92ff/README.md#L34) — Build-on-save diagnostics are opt-in. src/Config.zig:16-19 and src/Server.zig:782-785,824 enable this automatically on supported setups when the build declares a check step.
