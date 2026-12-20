package compose

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/docker/cli/cli/command"
	"github.com/spf13/cobra"

	"github.com/docker/compose/v5/pkg/api"
	"github.com/docker/compose/v5/pkg/compose"

	"github.com/docker/compose/v5/internal/companion"
)

const soundDebounceWindow = 500 * time.Millisecond

// companionCommand creates the companion command and registers its subcommands.
// Companion provides additional monitoring capabilities for Docker Compose projects.
func companionCommand(
	p *ProjectOptions,
	dockerCli command.Cli,
	backendOptions *BackendOptions,
) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "companion",
		Short: "Monitor Docker Compose containers",
		Args:  cobra.NoArgs,
	}

	cmd.AddCommand(companionWatchCommand(p, dockerCli, backendOptions))
	return cmd
}

// companionWatchCommand creates the watch subcommand.
// It listens for Docker Compose container events and reports their status in real time.
func companionWatchCommand(
	p *ProjectOptions,
	dockerCli command.Cli,
	backendOptions *BackendOptions,
) *cobra.Command {
	opts := &composeOptions{
		ProjectOptions: p,
	}

	cmd := &cobra.Command{
		Use:   "watch",
		Short: "Watch container events and report their status",
		Args:  cobra.NoArgs,
		RunE: Adapt(func(ctx context.Context, args []string) error {
			_, projectName, err := opts.projectOrName(ctx, dockerCli)
			if err != nil {
				return err
			}

			backend, err := compose.NewComposeService(
				dockerCli,
				backendOptions.Options...,
			)
			if err != nil {
				return err
			}

			fmt.Fprintf(
				dockerCli.Out(),
				"Companion is watching project: %s\n",
				projectName,
			)
			consoleNotifier := companion.NewConsoleNotifier(dockerCli.Out())
			soundNotifier := companion.NewSoundNotifier(
				systemSoundPlayer{},
				map[companion.EventLevel]string{
					companion.LevelInfo:    "internal/companion/sounds/info.wav",
					companion.LevelWarning: "internal/companion/sounds/warning.wav",
					companion.LevelError:   "internal/companion/sounds/error.wav",
				},
			)
			soundBatcher := companion.NewSoundBatcher(soundNotifier, soundDebounceWindow)
			notifier := companion.NewMultiNotifier(consoleNotifier, soundBatcher)

			// Subscribe to container events for the current Compose project.
			eventsErr := backend.Events(ctx, projectName, api.EventsOptions{
				// Process each event and send relevant notifications to the notifier.
				Consumer: func(event api.Event) error {
					notification, ok := companion.HandleEvent(event)
					if !ok {
						return nil
					}

					return notifier.Notify(notification)
				},
			})
			return errors.Join(eventsErr, soundBatcher.Close())
		}),
	}

	return cmd
}
