// Copyright 2022-2026 University Library Basel
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cmd

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path"
	"strings"
	"syscall"
	"time"

	"emperror.dev/errors"
	"github.com/chromedp/cdproto/cdp"
	iop "github.com/chromedp/cdproto/io"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/ocfl-archive/filesystem/pkg/writefs"
	"github.com/ocfl-archive/filesystem/pkg/zipfs"
	"github.com/ocfl-archive/gocfl/gocfl-cli/v4/data/displaydata"
	"github.com/ocfl-archive/gocfl/gocfl-cli/v4/gocfl/cmd/display"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/storageroot"
	"github.com/spf13/cobra"
)

var displayCmd = &cobra.Command{
	Use:     "display [path to ocfl structure]",
	Aliases: []string{"viewer"},
	Short:   "show content of ocfl object in webbrowser",
	//Long:    "an utterly useless command for testing",
	Example: "gocfl display ./archive.zip",
	Args:    cobra.MinimumNArgs(1),
	RunE:    doDisplay,
}

/*
[Display]
# --display-addr
Addr = "localhost:8080"
# --display-external-addr
ExternalAddr = "http://localhost:8080"
# --display-templates
Templates = "./data/displaydata/templates"
*/

func initDisplay() {
	displayCmd.Flags().StringP("display-addr", "a", "localhost:8080", "address to listen on")
	displayCmd.Flags().StringP("display-external-addr", "e", "http://localhost:8080", "external address to access the server")
	displayCmd.Flags().StringP("display-templates", "t", "", "path to templates")
	displayCmd.Flags().StringP("display-tls-cert", "c", "", "path to tls certificate")
	displayCmd.Flags().StringP("display-tls-key", "k", "", "path to tls certificate key")
	displayCmd.Flags().StringP("display-fullreport", "r", "", "path to pdf file with full report")
	displayCmd.Flags().StringSlice("display-reportareas", []string{}, "list of areas to include in the report")
	displayCmd.Flags().StringP("display-id", "i", "", "id of the report to display")
	displayCmd.MarkFlagsRequiredTogether("display-fullreport", "display-id")
}

// doDisplayConf updates the configuration based on the command line flags for the 'display' command.
func doDisplayConf(cmd *cobra.Command) error {
	if str := getFlagString(cmd, "display-addr"); str != "" {
		conf.Display.Addr = str
	}
	if str := getFlagString(cmd, "display-external-addr"); str != "" {
		conf.Display.AddrExt = str
	}
	if str := getFlagString(cmd, "display-templates"); str != "" {
		if err := conf.Display.Templates.UnmarshalText([]byte(str)); err != nil {
			logger.Error().Err(err).Msgf("invalid display-templates '%s' for flag 'display-templates' or 'Display.Templates' config file entry", str)
			return errors.Wrapf(err, "invalid display-templates '%s'", str)
		}
	}
	if str := getFlagString(cmd, "display-tls-cert"); str != "" {
		if err := conf.Display.CertFile.UnmarshalText([]byte(str)); err != nil {
			logger.Error().Err(err).Msgf("invalid display-tls-cert '%s' for flag 'display-tls-cert' or 'Display.CertFile' config file entry", str)
			return errors.Wrapf(err, "invalid display-tls-cert '%s'", str)
		}
	}
	if str := getFlagString(cmd, "display-tls-key"); str != "" {
		if err := conf.Display.KeyFile.UnmarshalText([]byte(str)); err != nil {
			logger.Error().Err(err).Msgf("invalid display-tls-key '%s' for flag 'display-tls-key' or 'Display.KeyFile' config file entry", str)
			return errors.Wrapf(err, "invalid display-tls-key '%s'", str)
		}
	}
	if str := getFlagString(cmd, "display-fullreport"); str != "" {
		if err := conf.Display.Report.UnmarshalText([]byte(str)); err != nil {
			logger.Error().Err(err).Msgf("invalid display-fullreport '%s' for flag 'display-fullreport' or 'Display.Report' config file entry", str)
			return errors.Wrapf(err, "invalid display-fullreport '%s'", str)
		}
	}
	if str := getFlagString(cmd, "display-id"); str != "" {
		conf.Display.Id = str
	}
	if strs := GetFlagStringSlice(cmd, "display-reportareas"); len(strs) != 0 {
		conf.Display.ReportAreas = strs
	}
	return nil
}

// doDisplay is the main function for the 'display' command.
// It starts a web server to display the content of an OCFL structure.
func doDisplay(cmd *cobra.Command, args []string) error {
	ocflPath := args[0]

	// Update configuration based on flags
	if err := doDisplayConf(cmd); err != nil {
		return err
	}

	logger.Info().Msgf("opening '%s'", ocflPath)

	ocflPath = writefs.RealPath(vfs, ocflPath)

	// Prepare access to the OCFL directory or zip file
	var destFS fs.FS
	if strings.ToLower(path.Ext(ocflPath)) == ".zip" {
		zipFS, err := zipfs.NewFSFile(vfs, ocflPath, logger.Logger())
		if err != nil {
			logger.Error().Err(err).Msgf("cannot open zip filesystem at '%s'", ocflPath)
			return errors.Wrapf(err, "cannot open zip filesystem at '%s'", ocflPath)
		}
		defer func() {
			_ = zipFS.Close()
		}()
		destFS = zipFS
	} else {
		var err error
		destFS, err = writefs.Sub(vfs, ocflPath)
		if err != nil {
			logger.Error().Err(err).Msgf("cannot get filesystem for '%s'", ocflPath)
			return errors.Wrapf(err, "cannot get filesystem for '%s'", ocflPath)
		}
		defer func() {
			if err := writefs.Close(destFS); err != nil {
				logger.Error().Err(err).Msgf("cannot close filesystem for '%s'", destFS)
			}
		}()
	}

	extensionParams, err := getExtensionParams(cmd)
	if err != nil {
		logger.Error().Err(err).Msg("cannot get extension params")
		return errors.Wrap(err, "cannot get extension params")
	}

	// Setup extension managers for storage root and object
	_, _, err = ocfl.SetupExtensionManager[storageroot.ExtensionManager](extensionParams, nil, logger)
	if err != nil {
		logger.Error().Err(err).Msg("cannot setup storage root extension manager")
		return errors.Wrap(err, "cannot setup storage root extension manager")
	}

	// Load storage root in read-only mode
	storageRoot, err := ocfl.LoadStorageRoot(ctx, destFS, extensionParams, nil, logger)
	if err != nil {
		logger.Error().Err(err).Msg("cannot load storage root")
		return errors.Wrap(err, "cannot load storage root")
	}
	defer func() {
		_ = storageRoot.Close()
	}()

	objectExtensionFS, err := getObjectExtensionFS(logger)
	if err != nil {
		logger.Error().Err(err).Msg("cannot get object default extensions")
		return errors.Wrap(err, "cannot get object default extensions")
	}
	objectExtensionManager, objectExtensionFactory, err := ocfl.SetupExtensionManager[object.ExtensionManager](extensionParams, objectExtensionFS, logger)
	if err != nil {
		logger.Error().Err(err).Msg("cannot setup object extension manager")
		return errors.Wrap(err, "cannot setup object extension manager")
	}
	defer func() {
		if err := objectExtensionManager.Terminate(); err != nil {
			logger.Error().Err(err).Msg("cannot terminate object extension manager")
		}
	}()

	// Setup display server
	urlC, _ := url.Parse(conf.Display.AddrExt)
	var templateFS fs.FS
	if conf.Display.Templates == "" {
		templateFS, err = writefs.Sub(displaydata.TemplateRoot, "templates")
		if err != nil {
			logger.Error().Err(err).Msg("cannot get templates")
			return errors.Wrap(err, "cannot get templates")
		}
	} else {
		templateFS = os.DirFS(conf.Display.Templates.String())
	}
	srv, err := display.NewServer(storageRoot, objectExtensionFactory, "gocfl", conf.Display.Addr, urlC, displaydata.WebRoot, templateFS, conf.Display.Report.String(), conf.Display.Id, conf.Display.ReportAreas, logger, io.Discard)
	if err != nil {
		logger.Error().Err(err).Msg("cannot create server")
		return errors.Wrap(err, "cannot create server")
	}

	go func() {
		if err := srv.ListenAndServe("", ""); err != nil {
			logger.Error().Err(err).Msgf("cannot start server")
			return
		}
	}()
	defer func() {
		_ = srv.Shutdown(context.Background())
	}()
	if conf.Display.Report == "" {
		done := make(chan os.Signal, 1)
		signal.Notify(done, syscall.SIGINT, syscall.SIGTERM, syscall.SIGKILL)
		fmt.Println("press ctrl+c to stop server")
		s0 := <-done
		fmt.Println("got signal:", s0)
		return nil
	}
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("no-sandbox", true), // Wichtig für manche Linux-User/Root-Modi
		chromedp.Flag("disable-gpu", true),
	)
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancelAlloc()

	// Kontext mit Allocator erstellen
	ctx, cancelCtx := chromedp.NewContext(allocCtx)
	defer cancelCtx()

	baseURL := srv.GetHTTPAddr()
	if conf.Display.AddrExt != "" {
		baseURL = conf.Display.AddrExt
	}

	// Wait for server readiness
	pingURL, errPing := url.JoinPath(srv.GetHTTPAddr(), "/ping")
	if errPing == nil {
		tr := &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
		client := &http.Client{Transport: tr, Timeout: 500 * time.Millisecond}
		for range 50 {
			resp, err := client.Get(pingURL)
			if err == nil {
				_ = resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					break
				}
			}
			time.Sleep(50 * time.Millisecond)
		}
	}

	u, err := url.JoinPath(baseURL, "/object/id", conf.Display.Id, "/report")
	if err != nil {
		logger.Error().Err(err).Msg("Fehler beim Erstellen der URL")
		return errors.Wrap(err, "Fehler beim Erstellen der URL")
	}
	u += "?full&polyfilled=false"
	logger.Info().Msgf("Navigiere zu %s - %s", baseURL, u)

	err = func() error {
		if _, err := chromedp.Run(ctx, chromedp.Navigate(u)); err != nil {
			return err
		}

		target := chromedp.FromContext(ctx).Target
		printBackground := true
		pdf, err := cdp.Call(ctx, target, page.PrintToPDF, page.PrintToPDFParams{
			PrintBackground: &printBackground,
			PaperWidth:      8.27,
			PaperHeight:     11.69,
			TransferMode:    page.PrintToPDFTransferModeReturnAsStream,
		})
		if err != nil {
			return err
		}
		defer func() {
			_, _ = cdp.Call(context.Background(), target, iop.Close, iop.CloseParams{Handle: pdf.Stream})
		}()

		file, err := os.Create(conf.Display.Report.String())
		if err != nil {
			logger.Error().Err(err).Msgf("Fehler beim Erstellen der Ausgabedatei %s", conf.Display.Report.String())
			return errors.Wrapf(err, "Fehler beim Erstellen der Ausgabedatei %s", conf.Display.Report.String())
		}
		defer func() {
			_ = file.Close()
		}()
		for {
			data, err := cdp.Call(ctx, target, iop.Read, iop.ReadParams{Handle: pdf.Stream})
			if err != nil {
				logger.Error().Err(err).Msg("Fehler beim Lesen des PDFs")
				return errors.Wrap(err, "Fehler beim Lesen des PDFs")
			}

			if len(data.Data) > 0 {
				if _, err := file.Write(data.Data); err != nil {
					logger.Error().Err(err).Msg("Fehler beim Schreiben des PDFs")
					return errors.Wrap(err, "Fehler beim Schreiben des PDFs")
				}
			}

			if data.EOF {
				break
			}
		}
		return file.Sync()
	}()
	if err != nil {
		logger.Error().Err(err).Msgf("Fehler beim Erstellen des PDFs - %s", u)
		return errors.Wrapf(err, "Fehler beim Erstellen des PDFs - %s", u)
	}

	logger.Info().Msgf("PDF %s erfolgreich erstellt!", conf.Display.Report.String())
	logger.Info().Msg("server stopped")
	return nil
}
