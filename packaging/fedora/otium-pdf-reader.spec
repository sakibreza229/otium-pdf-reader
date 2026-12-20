Name:           otium-pdf-reader
Version:        3.1.2
Release:        1%{?dist}
Summary:        Minimal, distraction-free PDF viewer for the Kitty terminal

License:        AGPL-3.0-or-later
URL:            https://github.com/sakibreza229/otium-pdf-reader
Source0:        %{url}/archive/refs/tags/v%{version}.tar.gz

Provides:       otium = %{version}-%{release}

BuildRequires:  golang >= 1.26
BuildRequires:  gcc
Recommends:     kitty

%description
otium is a minimal, distraction-free PDF viewer for the Kitty terminal,
built on MuPDF via go-fitz. It renders pages with the Kitty graphics
protocol and supports zoom, pan, page navigation, a help overlay, and
remembers status bar visibility and the last page per document.

%prep
%autosetup -n %{name}-%{version}

%build
mkdir -p build
export CGO_ENABLED=1
go build -buildmode=pie -trimpath -mod=readonly \
  -ldflags "-s -w -linkmode external -extldflags '%{build_ldflags}' -X main.version=%{version}" \
  -o build/otium .

%check
go test ./...

%install
install -Dm755 build/otium %{buildroot}%{_bindir}/otium

%files
%license LICENSE NOTICE
%doc README.md
%{_bindir}/otium

%changelog
* Sun Dec 20 2026 Sakib Reza <sakibreza229@gmail.com> - 3.1.2-1
- Update to 3.1.2 with mouse wheel, > command prompt, commands overlay, and neko presets

* Sun Dec 20 2026 Sakib Reza <sakibreza229@gmail.com> - 2.3.0-1
- Update to 2.3.0 with OSC 22 pointer shape and terminal/status bar fixes

* Sat Dec 19 2026 Sakib Reza <sakibreza229@gmail.com> - 2.2.0-1
- Update to 2.2.0 with highlighted status bar and sleeping neko overlay

* Sat Dec 19 2026 Sakib Reza <sakibreza229@gmail.com> - 2.1.0-1
- Update to 2.1.0 with status bar improvements and input refactor

* Sat Dec 12 2026 Sakib Reza <sakibreza229@gmail.com> - 1.1.0-1
- Update to 1.1.0 with theme-aware and dark-background transparency

* Sun Dec 06 2026 Sakib Reza <sakibreza229@gmail.com> - 0.1.0-1
- Initial package for otium 0.1.0
