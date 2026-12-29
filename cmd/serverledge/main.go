package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/serverledge-faas/serverledge/internal/api"
	"github.com/serverledge-faas/serverledge/internal/cache"
	"github.com/serverledge-faas/serverledge/internal/config"
	"github.com/serverledge-faas/serverledge/internal/container"
	"github.com/serverledge-faas/serverledge/internal/function"
	"github.com/serverledge-faas/serverledge/internal/metrics"
	"github.com/serverledge-faas/serverledge/internal/node"
	"github.com/serverledge-faas/serverledge/internal/registration"
	"github.com/serverledge-faas/serverledge/internal/scheduling"
	"github.com/serverledge-faas/serverledge/internal/telemetry"
	"github.com/serverledge-faas/serverledge/internal/workflow"
)

func main() {
	configFileName := ""
	if len(os.Args) > 1 {
		configFileName = os.Args[1]
	}
	config.ReadConfiguration(configFileName)

	//setting up cache parameters
	api.CacheSetup()

	// Initialize the function storage
	function.InitStorage(config.GetString(config.FUNCTION_STORAGE_TYPE, "garage"))

	// Choose the mechanism used for local registry population
	container.ChooseMechanism(config.GetString(config.PULL_MECHANISM, "base"))

	// Choose the docker images' eviction policy
	evictionPolicyTpe := config.GetString(config.IMAGES_EVICTION_POLICY, "random")
	if evictionPolicyTpe == "random" {
		// Read the random eviction policy parameter
		p := config.GetFloat(config.IMAGES_EVICTION_POLICY_PROBABILITY, 0.5)
		container.ConfEvictionPolicy(evictionPolicyTpe, p)
	}

	// TODO If a new eviction policy is added, manage the relative parameters

	// register to etcd, this way server is visible to the others under a given local area
	myArea := config.GetString(config.REGISTRY_AREA, "ROME")
	myId := config.GetString(config.REGISTRY_NODE_ID, "")
	if myId == "" {
		node.LocalNode = node.NewRandomIdentifier(myArea)
	} else {
		node.LocalNode = node.NewIdentifier(myId, myArea)
	}
	log.Printf("Local node id: %s (arch: %v)", node.LocalNode.String(), node.LocalNode.Arch)

	myArch := config.GetString(config.NODE_ARCHITECTURE, "")
	if myArch != "" {
		node.LocalNode.Arch = myArch // otherwise, the auto-detected value is kept
	}

	err := registration.RegisterNode()
	if err != nil {
		log.Fatal(err)
	}

	metrics.Init()

	if config.GetBool(config.TRACING_ENABLED, false) {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()

		tracesOutfile := config.GetString(config.TRACING_OUTFILE, "")
		if len(tracesOutfile) < 1 {
			tracesOutfile = fmt.Sprintf("traces-%s.json", time.Now().Format("20060102-150405"))
		}
		log.Printf("Enabling tracing to %s\n", tracesOutfile)
		otelShutdown, err := telemetry.SetupOTelSDK(ctx, tracesOutfile)
		if err != nil {
			log.Fatal(err)
		}
		// Handle shutdown properly so nothing leaks.
		defer func() {
			err = errors.Join(err, otelShutdown(context.Background()))
		}()
	}

	e := echo.New()

	// Register a signal handler to cleanup things on termination
	api.RegisterTerminationHandler(e)

	// Function scheduling policy
	schedulingPolicy := api.CreateSchedulingPolicy()
	go scheduling.Run(schedulingPolicy)

	// Workflow offloading policy
	workflow.CreateOffloadingPolicy()

	err = registration.StartMonitoring()
	if err != nil {
		log.Fatal(err)
	}

	// Init the cache and set onEviction function
	log.Printf("Create the cache and set the handler for evicted elements\n")
	cache.GetCacheInstance().SetOnEvicted(onEvicted)

	api.StartAPIServer(e)
}

// onEvicted is the function used from the cache when an element has been deleted
func onEvicted(key string, obj interface{}) {
	if f, ok := obj.(*function.Function); ok {
		node.ShutdownWarmContainersFor(f)
	}
}
